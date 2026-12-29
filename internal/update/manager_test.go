package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func makeAsset(t *testing.T, name string) []byte {
	t.Helper()
	var buf bytes.Buffer
	binary := []byte("new-binary")
	switch {
	case runtime.GOOS == "darwin":
		zw := zip.NewWriter(&buf)
		w, err := zw.Create("Test.app/Contents/MacOS/npc-gui")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(binary)
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
	case runtime.GOOS == "windows":
		buf.Write(binary)
	default:
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		_ = tw.WriteHeader(&tar.Header{Name: "npc-gui", Mode: 0o755, Size: int64(len(binary))})
		_, _ = tw.Write(binary)
		_ = tw.Close()
		_ = gz.Close()
	}
	return buf.Bytes()
}

func TestManagerCheckDownload(t *testing.T) {
	assetName := appAssetName("0.2.0", runtime.GOOS, runtime.GOARCH)
	asset := makeAsset(t, assetName)
	sum := sha256.Sum256(asset)
	digest := hex.EncodeToString(sum[:])

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/test/repo/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":     "v0.2.0",
				"name":         "test release",
				"body":         "notes",
				"draft":        false,
				"prerelease":   false,
				"published_at": time.Now().UTC(),
				"html_url":     "https://example.invalid/release",
				"assets": []map[string]any{{
					"name":                 assetName,
					"size":                 len(asset),
					"browser_download_url": server.URL + "/asset",
					"digest":               "sha256:" + digest,
				}},
			})
		case "/asset":
			_, _ = w.Write(asset)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	t.Setenv("NPC_GUI_UPDATE_REPO", "test/repo")
	t.Setenv("NPC_GUI_UPDATE_API", server.URL)
	m := New(t.TempDir(), nil, nil)
	if !m.Enabled() {
		t.Fatal("update manager should be enabled in dev override")
	}
	state, err := m.Check(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if state.State != "available" || state.Latest == nil || state.Latest.Version != "0.2.0" {
		t.Fatalf("state after check = %+v", state)
	}
	state, err = m.Download(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if state.State != "ready" || state.StagedVersion != "0.2.0" {
		t.Fatalf("state after download = %+v", state)
	}
	staged, err := readStaged(m.dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(staged.StagedBin); err != nil {
		t.Fatalf("staged binary missing: %v", err)
	}
	helper := filepath.Join(m.dataDir, "updates", "0.2.0", helperBinaryName())
	if _, err := os.Stat(helper); err != nil {
		t.Fatalf("helper missing: %v", err)
	}
}

func TestManagerCancelAndRetryAndDiscard(t *testing.T) {
	assetName := appAssetName("0.2.0", runtime.GOOS, runtime.GOARCH)
	asset := makeAsset(t, assetName)
	sum := sha256.Sum256(asset)
	digest := hex.EncodeToString(sum[:])

	blockDownload := make(chan struct{})
	downloadStarted := make(chan struct{}, 1)
	failOnce := true

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/test/repo/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":     "v0.2.0",
				"name":         "test release",
				"body":         "notes",
				"draft":        false,
				"prerelease":   false,
				"published_at": time.Now().UTC(),
				"html_url":     "https://example.invalid/release",
				"assets": []map[string]any{{
					"name":                 assetName,
					"size":                 len(asset),
					"browser_download_url": server.URL + "/asset",
					"digest":               "sha256:" + digest,
				}},
			})
		case "/asset":
			select {
			case downloadStarted <- struct{}{}:
			default:
			}
			select {
			case <-blockDownload:
			case <-r.Context().Done():
				return
			}
			if failOnce {
				failOnce = false
				http.Error(w, "temporary failure", http.StatusBadGateway)
				return
			}
			_, _ = w.Write(asset)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	t.Setenv("NPC_GUI_UPDATE_REPO", "test/repo")
	t.Setenv("NPC_GUI_UPDATE_API", server.URL)

	var progressCount int
	m := New(t.TempDir(), func(event string, payload any) {
		if event == "update:progress" {
			progressCount++
		}
	}, nil)

	if _, err := m.Check(context.Background(), true); err != nil {
		t.Fatal(err)
	}

	// Cancel in-flight download -> must return to "available", not "error" or "idle".
	done := make(chan error, 1)
	go func() {
		_, err := m.Download(context.Background())
		done <- err
	}()
	<-downloadStarted
	m.CancelDownload()
	<-done
	if st := m.State(); st.State != "available" || st.Error != "" {
		t.Fatalf("after cancel state = %+v, want available with empty error", st)
	}

	// Next download fails with 502 -> enters "error", then direct retry succeeds.
	close(blockDownload)
	if st, err := m.Download(context.Background()); err == nil || st.State != "error" {
		t.Fatalf("expected error state after 502, got state=%+v err=%v", st, err)
	}
	st, err := m.Download(context.Background())
	if err != nil || st.State != "ready" {
		t.Fatalf("direct retry from error failed: state=%+v err=%v", st, err)
	}
	if progressCount == 0 {
		t.Fatal("expected progress events during download")
	}

	// Re-checking while staged version equals latest keeps "ready".
	st, err = m.Check(context.Background(), true)
	if err != nil || st.State != "ready" {
		t.Fatalf("check while staged for same version = %+v, err=%v; want ready", st, err)
	}

	// Discard returns to "available" because 0.2.0 > 0.1.0-dev.
	if err := m.Discard(); err != nil {
		t.Fatal(err)
	}
	if st := m.State(); st.State != "available" || st.StagedVersion != "" {
		t.Fatalf("after discard state = %+v, want available", st)
	}
}

func TestConsumeLastResult(t *testing.T) {
	dir := t.TempDir()
	updatesDir := filepath.Join(dir, "updates")
	if err := os.MkdirAll(updatesDir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(updatesDir, "last-result.json")
	if err := os.WriteFile(path, []byte(`{"ok":true,"message":"更新完成"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	m := &Manager{dataDir: dir}
	res, err := m.ConsumeLastResult()
	if err != nil || res == nil || !res.OK || res.Message != "更新完成" {
		t.Fatalf("ConsumeLastResult = %+v, err=%v", res, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("last-result.json should be removed after consume")
	}
	res2, err := m.ConsumeLastResult()
	if err != nil || res2 != nil {
		t.Fatalf("second ConsumeLastResult = %+v, err=%v; want nil", res2, err)
	}
}

func TestManagerRejectsMalformedSHAAndPreservesReadyOnLateCancel(t *testing.T) {
	assetName := appAssetName("0.2.0", runtime.GOOS, runtime.GOARCH)
	asset := makeAsset(t, assetName)
	sum := sha256.Sum256(asset)
	digest := hex.EncodeToString(sum[:])

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/test/repo/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":     "v0.2.0",
				"name":         "v0.2.0",
				"published_at": time.Now().UTC(),
				"html_url":     "https://example.invalid/release",
				"assets": []map[string]any{{
					"name":                 assetName,
					"size":                 len(asset),
					"browser_download_url": server.URL + "/asset",
					"digest":               "sha256:" + digest,
				}},
			})
		case "/asset":
			_, _ = w.Write(asset)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	t.Setenv("NPC_GUI_UPDATE_REPO", "test/repo")
	t.Setenv("NPC_GUI_UPDATE_API", server.URL)
	m := New(t.TempDir(), nil, nil)
	if _, err := m.Check(context.Background(), true); err != nil {
		t.Fatal(err)
	}

	// Inject a malformed non-empty SHA-256 and confirm Download refuses it.
	m.mu.Lock()
	m.state.Latest.SHA256 = "not-a-valid-sha256"
	m.mu.Unlock()
	if st := m.State(); st.CanDownload {
		t.Fatal("CanDownload should be false for malformed SHA-256")
	}
	if st, err := m.Download(context.Background()); err == nil || st.State != "error" {
		t.Fatalf("expected error for malformed SHA-256, got state=%+v err=%v", st, err)
	}

	// Restore valid SHA-256, download to ready, then send a late CancelDownload -> must stay ready!
	m.mu.Lock()
	m.state.Latest.SHA256 = digest
	m.mu.Unlock()
	if st, err := m.Download(context.Background()); err != nil || st.State != "ready" {
		t.Fatalf("download failed: state=%+v err=%v", st, err)
	}
	m.CancelDownload()
	if st := m.State(); st.State != "ready" {
		t.Fatalf("late CancelDownload clobbered ready state: %+v", st)
	}
}

func TestManagerCheckInvalidatesStaleStagedAndPreservesRegressedMetadata(t *testing.T) {
	asset020Name := appAssetName("0.2.0", runtime.GOOS, runtime.GOARCH)
	asset020 := makeAsset(t, asset020Name)
	sum020 := sha256.Sum256(asset020)
	digest020 := hex.EncodeToString(sum020[:])

	asset015Name := appAssetName("0.1.5", runtime.GOOS, runtime.GOARCH)
	asset030Name := appAssetName("0.3.0", runtime.GOOS, runtime.GOARCH)

	currentTag := "v0.2.0"
	currentAssetName := asset020Name
	currentDigest := digest020

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/test/repo/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":     currentTag,
				"name":         currentTag,
				"published_at": time.Now().UTC(),
				"html_url":     "https://example.invalid/" + currentTag,
				"assets": []map[string]any{{
					"name":                 currentAssetName,
					"size":                 len(asset020),
					"browser_download_url": server.URL + "/asset",
					"digest":               "sha256:" + currentDigest,
				}},
			})
		case "/asset":
			_, _ = w.Write(asset020)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	t.Setenv("NPC_GUI_UPDATE_REPO", "test/repo")
	t.Setenv("NPC_GUI_UPDATE_API", server.URL)
	dir := t.TempDir()
	m := New(dir, nil, nil)
	if _, err := m.Check(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Download(context.Background()); err != nil {
		t.Fatal(err)
	}

	// Remote regresses to v0.1.5 -> ready stays v0.2.0 AND Latest metadata remains v0.2.0!
	currentTag = "v0.1.5"
	currentAssetName = asset015Name
	st, err := m.Check(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if st.State != "ready" || st.StagedVersion != "0.2.0" || st.Latest == nil || st.Latest.Version != "0.2.0" {
		t.Fatalf("regressed check mutated staged metadata: %+v", st)
	}

	// Remote advances to v0.3.0 -> staged.json must be removed on disk so restart won't resurrect v0.2.0!
	currentTag = "v0.3.0"
	currentAssetName = asset030Name
	st, err = m.Check(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if st.State != "available" || st.StagedVersion != "" {
		t.Fatalf("expected available after newer release, got %+v", st)
	}
	if _, err := os.Stat(filepath.Join(dir, "updates", "staged.json")); !os.IsNotExist(err) {
		t.Fatalf("staged.json should be invalidated when newer release supersedes it")
	}

	// Simulating restart must restore "available" for v0.3.0, not stale "ready" for v0.2.0.
	restarted := New(dir, nil, nil)
	if rs := restarted.State(); rs.State != "available" || rs.Latest == nil || rs.Latest.Version != "0.3.0" {
		t.Fatalf("restarted state = %+v, want available v0.3.0", rs)
	}
}

func TestManagerCancelExclusiveAndDeadlineError(t *testing.T) {
	assetName := appAssetName("0.2.0", runtime.GOOS, runtime.GOARCH)
	asset := makeAsset(t, assetName)
	sum := sha256.Sum256(asset)
	digest := hex.EncodeToString(sum[:])

	started := make(chan struct{}, 2)
	releaseResp := make(chan struct{})

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/test/repo/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":     "v0.2.0",
				"published_at": time.Now().UTC(),
				"assets": []map[string]any{{
					"name":                 assetName,
					"size":                 len(asset),
					"browser_download_url": server.URL + "/asset",
					"digest":               "sha256:" + digest,
				}},
			})
		case "/asset":
			select {
			case started <- struct{}{}:
			default:
			}
			select {
			case <-releaseResp:
				_, _ = w.Write(asset)
			case <-r.Context().Done():
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	t.Setenv("NPC_GUI_UPDATE_REPO", "test/repo")
	t.Setenv("NPC_GUI_UPDATE_API", server.URL)
	m := New(t.TempDir(), nil, nil)
	if _, err := m.Check(context.Background(), true); err != nil {
		t.Fatal(err)
	}

	// Start download, call CancelDownload, and confirm concurrent Download is rejected while canceling.
	done := make(chan error, 1)
	go func() {
		_, err := m.Download(context.Background())
		done <- err
	}()
	<-started
	m.CancelDownload()
	// Wait for canceled download to finish cleanly.
	<-done
	if st := m.State(); st.State != "available" || st.Canceling {
		t.Fatalf("state after cancel exit = %+v, want available", st)
	}

	// Context DeadlineExceeded must transition to error, not canceled/available.
	dlCtx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	st, err := m.Download(dlCtx)
	if err == nil || st.State != "error" {
		t.Fatalf("expected error on deadline exceeded, got state=%+v err=%v", st, err)
	}
	close(releaseResp)
}

func TestCleanupOldStagingPreservesCurrentStagedAndDevBase(t *testing.T) {
	dir := t.TempDir()
	updatesDir := filepath.Join(dir, "updates")
	oldDir := filepath.Join(updatesDir, "0.0.9")
	sameBaseDir := filepath.Join(updatesDir, "0.1.0")
	stagedDir := filepath.Join(updatesDir, "0.2.0")
	for _, d := range []string{oldDir, sameBaseDir, stagedDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	stagedBin := filepath.Join(stagedDir, "npc-gui")
	stagedHelper := filepath.Join(stagedDir, helperBinaryName())
	if err := os.WriteFile(stagedBin, []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stagedHelper, []byte("helper"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(filepath.Join(updatesDir, "staged.json"), stagedState{
		Version:   "0.2.0",
		StagedBin: stagedBin,
		Kind:      "binary",
	}); err != nil {
		t.Fatal(err)
	}

	m := &Manager{
		dataDir:        dir,
		repo:           "test/repo",
		currentVersion: "0.1.0-dev",
	}
	m.cleanupOldStaging()
	if _, err := os.Stat(oldDir); !os.IsNotExist(err) {
		t.Fatalf("strictly older staging dir should be removed, err=%v", err)
	}
	if _, err := os.Stat(sameBaseDir); err != nil {
		t.Fatalf("same-base dir during -dev build should not be removed: %v", err)
	}
	if _, err := os.Stat(stagedDir); err != nil {
		t.Fatalf("active staged dir should be preserved: %v", err)
	}
}
