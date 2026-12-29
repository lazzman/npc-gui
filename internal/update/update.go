package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"npc-gui/internal/buildinfo"
	"npc-gui/internal/ghrelease"
	"npc-gui/internal/model"
	"npc-gui/internal/platform"
)

// LastResult records the outcome written by the updater helper after restart.
type LastResult struct {
	OK         bool   `json:"ok"`
	Message    string `json:"message"`
	Target     string `json:"target,omitempty"`
	Kind       string `json:"kind,omitempty"`
	FinishedAt int64  `json:"finishedAt,omitempty"`
	OS         string `json:"os,omitempty"`
}

// Emitter receives Wails events.
type Emitter func(event string, payload any)

// Manager checks, downloads and stages application updates.
type Manager struct {
	mu             sync.Mutex
	dataDir        string
	repo           string
	currentVersion string
	mirror         string
	apiBase        string
	emit           Emitter
	logger         *slog.Logger
	state          model.UpdateStateInfo
	seq            uint64
	downloadID     uint64
	downloading    bool
	canceling      bool
	discarding     bool
	cancel         context.CancelFunc
}

type cachedRelease struct {
	CheckedAt int64            `json:"checkedAt"`
	Latest    model.UpdateInfo `json:"latest"`
}

type stagedState struct {
	Version    string `json:"version"`
	AssetName  string `json:"assetName"`
	StagedBin  string `json:"stagedBin"`
	StagedApp  string `json:"stagedApp,omitempty"`
	Kind       string `json:"kind"`
	Downloaded int64  `json:"downloadedAt"`
}

// New creates an update manager for the current build.
func New(dataDir string, emit Emitter, logger *slog.Logger) *Manager {
	if logger == nil {
		logger = slog.Default()
	}
	repo := buildinfo.UpdateRepo()
	version := buildinfo.Version
	if !buildinfo.IsRelease() {
		if override := strings.TrimSpace(os.Getenv("NPC_GUI_UPDATE_REPO")); override != "" && version == "0.1.0-dev" {
			repo = override
		} else {
			repo = ""
		}
	}
	m := &Manager{
		dataDir:        dataDir,
		repo:           repo,
		currentVersion: version,
		emit:           emit,
		logger:         logger,
	}
	m.state = model.UpdateStateInfo{State: model.UpdateIdle, CurrentVersion: version}
	if !buildinfo.IsRelease() {
		m.apiBase = strings.TrimSpace(os.Getenv("NPC_GUI_UPDATE_API"))
	}
	if repo == "" {
		m.state.State = model.UpdateDisabled
	}
	m.cleanupOldStaging()
	m.loadStaged()
	m.loadCache()
	return m
}

// Enabled reports whether this build can check for updates.
func (m *Manager) Enabled() bool {
	return strings.TrimSpace(m.repo) != ""
}

// Repo returns the configured GitHub repository slug.
func (m *Manager) Repo() string {
	return strings.TrimSpace(m.repo)
}

// ConsumeLastResult reads and deletes updates/last-result.json if present.
func (m *Manager) ConsumeLastResult() (*LastResult, error) {
	path := filepath.Join(m.dataDir, "updates", "last-result.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	_ = os.Remove(path)
	var res LastResult
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// SetMirror sets an optional download mirror prefix.
func (m *Manager) SetMirror(prefix string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.mirror = strings.TrimSpace(prefix)
}

// State returns a copy of the current update state.
func (m *Manager) State() model.UpdateStateInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshotLocked()
}

func (m *Manager) snapshotLocked() model.UpdateStateInfo {
	out := m.state
	out.Seq = m.seq
	out.Canceling = m.canceling
	out.CanDownload = m.canDownloadLocked()
	if out.Latest != nil {
		latest := *out.Latest
		out.Latest = &latest
	}
	if out.Progress != nil {
		progress := *out.Progress
		out.Progress = &progress
	}
	return out
}

func (m *Manager) canDownloadLocked() bool {
	if !m.Enabled() || m.state.Latest == nil {
		return false
	}
	latest := m.state.Latest
	if ghrelease.CompareVersions(latest.Version, m.currentVersion) <= 0 {
		return false
	}
	if strings.TrimSpace(latest.AssetName) == "" || strings.TrimSpace(latest.DownloadURL) == "" {
		return false
	}
	return ghrelease.NormalizeSHA256(latest.SHA256) != ""
}

func (m *Manager) setState(state string, errMsg string) {
	m.seq++
	m.state.Seq = m.seq
	m.state.State = state
	m.state.Error = errMsg
	if state != model.UpdateDownloading && state != model.UpdateApplying {
		// Keep progress only during transfer/applying.
		if state != model.UpdateReady {
			m.state.Progress = nil
		}
	}
	m.emitState()
}

func (m *Manager) emitState() {
	if m.emit == nil {
		return
	}
	m.emit("update:state", m.snapshotLocked())
}

func (m *Manager) emitProgress(stage string, received, total, bytesPerSec int64) {
	percent := 0.0
	if total > 0 {
		percent = float64(received) / float64(total) * 100
		if percent > 100 {
			percent = 100
		}
	}
	m.seq++
	p := model.UpdateProgress{
		Seq:         m.seq,
		Stage:       stage,
		Received:    received,
		Total:       total,
		Percent:     percent,
		BytesPerSec: bytesPerSec,
	}
	m.state.Seq = m.seq
	m.state.Progress = &p
	if m.emit != nil {
		m.emit("update:progress", p)
	}
}

// Check queries GitHub for the latest release.
func (m *Manager) Check(ctx context.Context, force bool) (model.UpdateStateInfo, error) {
	m.mu.Lock()
	if !m.Enabled() {
		m.state.State = model.UpdateDisabled
		out := m.snapshotLocked()
		m.mu.Unlock()
		return out, nil
	}
	if m.downloading || m.discarding || m.state.State == model.UpdateDownloading || m.state.State == model.UpdateApplying {
		out := m.snapshotLocked()
		m.mu.Unlock()
		return out, nil
	}
	if !force && m.state.CheckedAt > 0 && time.Since(time.UnixMilli(m.state.CheckedAt)) < 24*time.Hour {
		out := m.snapshotLocked()
		m.mu.Unlock()
		return out, nil
	}
	wasReady := m.state.State == model.UpdateReady
	stagedVersion := m.state.StagedVersion
	var prevLatest *model.UpdateInfo
	if m.state.Latest != nil {
		cp := *m.state.Latest
		prevLatest = &cp
	}
	m.seq++
	m.state.State = model.UpdateChecking
	m.state.Error = ""
	m.emitState()
	repo := m.repo
	mirror := m.mirror
	apiBase := m.apiBase
	m.mu.Unlock()

	cl := ghrelease.NewClient(repo)
	cl.APIBase = apiBase
	cl.MirrorPrefix = mirror
	rel, err := cl.Latest(ctx)
	if err != nil {
		m.mu.Lock()
		m.setState(model.UpdateError, err.Error())
		out := m.snapshotLocked()
		m.mu.Unlock()
		return out, err
	}
	latest := model.UpdateInfo{
		Version:     ghrelease.NormalizeVersion(rel.TagName),
		Tag:         rel.TagName,
		Name:        rel.Name,
		Notes:       rel.Body,
		ReleaseURL:  rel.HTMLURL,
		PublishedAt: rel.PublishedAt.UnixMilli(),
	}
	asset := selectAsset(rel, latest.Version)
	if asset != nil {
		latest.AssetName = asset.Name
		latest.AssetSize = asset.Size
		latest.DownloadURL = asset.BrowserDownloadURL
		latest.SHA256 = expectedSHA(asset, nil)
	}
	if sums, err := cl.Checksums(ctx, rel); err == nil && asset != nil {
		if sum := ghrelease.NormalizeSHA256(sums[asset.Name]); sum != "" {
			latest.SHA256 = sum
		}
	}
	now := time.Now().UnixMilli()
	var invalidateStagedVersion string
	m.mu.Lock()
	m.state.CheckedAt = now
	if wasReady && stagedVersion != "" && ghrelease.CompareVersions(stagedVersion, latest.Version) >= 0 {
		// A downloaded update for this (or newer) version is still waiting for restart.
		// Preserve metadata matching the staged version if remote latest regressed.
		if ghrelease.CompareVersions(stagedVersion, latest.Version) == 0 {
			m.state.Latest = &latest
		} else if prevLatest != nil && ghrelease.CompareVersions(prevLatest.Version, stagedVersion) == 0 {
			m.state.Latest = prevLatest
		}
		m.state.State = model.UpdateReady
	} else if ghrelease.CompareVersions(latest.Version, m.currentVersion) > 0 {
		m.state.Latest = &latest
		if stagedVersion != "" && ghrelease.CompareVersions(stagedVersion, latest.Version) < 0 {
			invalidateStagedVersion = stagedVersion
			m.state.StagedVersion = ""
		}
		m.state.State = model.UpdateAvailable
	} else {
		m.state.Latest = &latest
		m.state.State = model.UpdateIdle
	}
	m.seq++
	m.state.Error = ""
	if invalidateStagedVersion != "" {
		_ = os.Remove(filepath.Join(m.dataDir, "updates", "staged.json"))
	}
	m.saveCacheLocked()
	m.emitState()
	out := m.snapshotLocked()
	m.mu.Unlock()
	if invalidateStagedVersion != "" {
		_ = os.RemoveAll(filepath.Join(m.dataDir, "updates", invalidateStagedVersion))
	}
	return out, nil
}

func selectAsset(rel *ghrelease.Release, version string) *ghrelease.Asset {
	name := appAssetName(version, runtime.GOOS, runtime.GOARCH)
	if a := rel.AssetByName(name); a != nil {
		return a
	}
	suffix := assetSuffix(runtime.GOOS, runtime.GOARCH)
	for i := range rel.Assets {
		if strings.HasSuffix(rel.Assets[i].Name, suffix) {
			return &rel.Assets[i]
		}
	}
	return nil
}

func appAssetName(version, goos, goarch string) string {
	switch goos {
	case "darwin":
		return fmt.Sprintf("npc-gui_%s_%s_%s.app.zip", version, goos, goarch)
	case "windows":
		return fmt.Sprintf("npc-gui_%s_%s_%s.exe", version, goos, goarch)
	default:
		return fmt.Sprintf("npc-gui_%s_%s_%s.tar.gz", version, goos, goarch)
	}
}

func assetSuffix(goos, goarch string) string {
	switch goos {
	case "darwin":
		return "_" + goos + "_" + goarch + ".app.zip"
	case "windows":
		return "_" + goos + "_" + goarch + ".exe"
	default:
		return "_" + goos + "_" + goarch + ".tar.gz"
	}
}

func expectedSHA(asset *ghrelease.Asset, sums map[string]string) string {
	if sums != nil {
		if sum := ghrelease.NormalizeSHA256(sums[asset.Name]); sum != "" {
			return sum
		}
	}
	return ghrelease.NormalizeSHA256(asset.Digest)
}

// Download downloads and stages the available update.
func (m *Manager) Download(ctx context.Context) (model.UpdateStateInfo, error) {
	m.mu.Lock()
	if m.downloading || m.discarding {
		out := m.snapshotLocked()
		m.mu.Unlock()
		return out, fmt.Errorf("更新任务正在处理中，请稍候")
	}
	canRetryError := m.state.State == model.UpdateError &&
		m.state.Latest != nil &&
		ghrelease.CompareVersions(m.state.Latest.Version, m.currentVersion) > 0
	if (m.state.State != model.UpdateAvailable && !canRetryError) || m.state.Latest == nil {
		out := m.snapshotLocked()
		m.mu.Unlock()
		return out, fmt.Errorf("当前没有可下载的更新")
	}
	info := *m.state.Latest
	repo := m.repo
	mirror := m.mirror
	apiBase := m.apiBase
	m.downloadID++
	myID := m.downloadID
	m.downloading = true
	m.canceling = false
	m.seq++
	m.state.State = model.UpdateDownloading
	m.state.Error = ""
	m.state.Progress = &model.UpdateProgress{Seq: m.seq, Stage: "准备下载", Total: info.AssetSize}
	runCtx, cancel := context.WithCancel(ctx)
	m.cancel = cancel
	m.emitState()
	m.mu.Unlock()
	defer func() {
		cancel()
		m.mu.Lock()
		if m.downloadID == myID {
			m.cancel = nil
			m.downloading = false
			m.canceling = false
		}
		m.mu.Unlock()
	}()

	cl := ghrelease.NewClient(repo)
	cl.APIBase = apiBase
	cl.MirrorPrefix = mirror
	stageDir := filepath.Join(m.dataDir, "updates", info.Version)
	if err := platform.EnsureDir(stageDir); err != nil {
		return m.failDownload(myID, err)
	}
	if info.AssetName == "" {
		return m.failDownload(myID, fmt.Errorf("该版本没有当前平台的更新资产"))
	}
	if info.DownloadURL == "" {
		return m.failDownload(myID, fmt.Errorf("更新资产缺少下载地址"))
	}
	validSHA := ghrelease.NormalizeSHA256(info.SHA256)
	if validSHA == "" {
		return m.failDownload(myID, fmt.Errorf("更新资产缺少有效的 SHA-256，已拒绝自动更新"))
	}
	info.SHA256 = validSHA
	// The asset is reconstructed from release info; download by URL.
	asset := ghrelease.Asset{
		Name:               info.AssetName,
		Size:               info.AssetSize,
		BrowserDownloadURL: info.DownloadURL,
		Digest:             validSHA,
	}
	cl.OnVerify = func() {
		m.mu.Lock()
		if m.downloadID == myID && !m.canceling {
			m.emitProgress("校验 SHA-256", 0, 0, 0)
		}
		m.mu.Unlock()
	}

	m.mu.Lock()
	if m.downloadID == myID && !m.canceling {
		m.emitProgress("下载更新", 0, info.AssetSize, 0)
	}
	m.mu.Unlock()

	startedAt := time.Now()
	lastSampleAt := startedAt
	var lastReceived int64
	var smoothedSpeed float64

	archivePath := filepath.Join(stageDir, info.AssetName)
	sum, err := cl.Download(runCtx, asset, archivePath, validSHA, func(received, total int64) {
		now := time.Now()
		var speed int64
		if received > 0 {
			dt := now.Sub(lastSampleAt).Seconds()
			delta := received - lastReceived
			if dt >= 0.08 && delta >= 0 {
				instant := float64(delta) / dt
				if smoothedSpeed <= 0 {
					smoothedSpeed = instant
				} else {
					smoothedSpeed = smoothedSpeed*0.65 + instant*0.35
				}
				lastSampleAt = now
				lastReceived = received
			} else if elapsed := now.Sub(startedAt).Seconds(); elapsed > 0 && smoothedSpeed <= 0 {
				smoothedSpeed = float64(received) / elapsed
			}
			speed = int64(smoothedSpeed)
		}
		m.mu.Lock()
		if m.downloadID == myID && !m.canceling {
			m.emitProgress("下载更新", received, total, speed)
		}
		m.mu.Unlock()
	})
	if err != nil {
		if m.isCanceledFor(myID) || errors.Is(err, context.Canceled) {
			_ = os.RemoveAll(stageDir)
			return m.finishCanceled(myID)
		}
		return m.failDownload(myID, err)
	}
	if m.isCanceledFor(myID) || errors.Is(runCtx.Err(), context.Canceled) {
		_ = os.RemoveAll(stageDir)
		return m.finishCanceled(myID)
	}
	if runCtx.Err() != nil {
		return m.failDownload(myID, fmt.Errorf("下载超时：%w", runCtx.Err()))
	}

	staged := stagedState{Version: info.Version, AssetName: info.AssetName, Kind: "binary", Downloaded: time.Now().UnixMilli()}
	if strings.HasSuffix(info.AssetName, ".app.zip") {
		m.mu.Lock()
		if m.downloadID == myID && !m.canceling {
			m.emitProgress("解压应用", 0, 0, 0)
		}
		m.mu.Unlock()
		appDir, binPath, err := extractAppZip(archivePath, stageDir)
		if err != nil {
			if m.isCanceledFor(myID) {
				_ = os.RemoveAll(stageDir)
				return m.finishCanceled(myID)
			}
			return m.failDownload(myID, err)
		}
		staged.Kind = "app"
		staged.StagedApp = appDir
		staged.StagedBin = binPath
	} else if strings.HasSuffix(info.AssetName, ".tar.gz") {
		m.mu.Lock()
		if m.downloadID == myID && !m.canceling {
			m.emitProgress("解压更新", 0, 0, 0)
		}
		m.mu.Unlock()
		binPath := filepath.Join(stageDir, "npc-gui")
		if err := extractTarBinary(archivePath, binPath); err != nil {
			if m.isCanceledFor(myID) {
				_ = os.RemoveAll(stageDir)
				return m.finishCanceled(myID)
			}
			return m.failDownload(myID, err)
		}
		staged.StagedBin = binPath
	} else {
		staged.StagedBin = archivePath
	}
	if m.isCanceledFor(myID) || errors.Is(runCtx.Err(), context.Canceled) {
		_ = os.RemoveAll(stageDir)
		return m.finishCanceled(myID)
	}
	if runCtx.Err() != nil {
		return m.failDownload(myID, fmt.Errorf("处理更新包超时：%w", runCtx.Err()))
	}
	helper := filepath.Join(stageDir, helperBinaryName())
	if err := copyFile(staged.StagedBin, helper, 0o755); err != nil {
		return m.failDownload(myID, err)
	}

	// Atomically verify cancellation before persisting staged.json and committing ready state.
	m.mu.Lock()
	if m.downloadID != myID || m.canceling || errors.Is(runCtx.Err(), context.Canceled) {
		m.mu.Unlock()
		_ = os.RemoveAll(stageDir)
		return m.finishCanceled(myID)
	}
	if runCtx.Err() != nil {
		m.mu.Unlock()
		return m.failDownload(myID, fmt.Errorf("处理更新包超时：%w", runCtx.Err()))
	}
	if err := writeJSON(filepath.Join(m.dataDir, "updates", "staged.json"), staged); err != nil {
		m.mu.Unlock()
		return m.failDownload(myID, err)
	}
	m.seq++
	m.state.State = model.UpdateReady
	m.state.StagedVersion = info.Version
	m.state.Progress = nil
	m.state.Error = ""
	m.state.Latest = &info
	m.downloading = false
	m.canceling = false
	m.cancel = nil
	m.emitState()
	out := m.snapshotLocked()
	m.mu.Unlock()
	m.logger.Info("update staged", "version", info.Version, "sha256", sum)
	return out, nil
}

func (m *Manager) isCanceledFor(id uint64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.downloadID != id || m.canceling
}

func (m *Manager) restStateLocked() string {
	if m.state.Latest != nil && ghrelease.CompareVersions(m.state.Latest.Version, m.currentVersion) > 0 {
		return model.UpdateAvailable
	}
	return model.UpdateIdle
}

func (m *Manager) finishCanceled(id uint64) (model.UpdateStateInfo, error) {
	m.mu.Lock()
	if m.downloadID == id {
		m.downloading = false
		m.canceling = false
		m.cancel = nil
		m.setState(m.restStateLocked(), "")
	}
	out := m.snapshotLocked()
	m.mu.Unlock()
	return out, context.Canceled
}

func (m *Manager) failDownload(id uint64, err error) (model.UpdateStateInfo, error) {
	m.mu.Lock()
	if m.downloadID == id {
		m.downloading = false
		m.canceling = false
		m.cancel = nil
		m.setState(model.UpdateError, err.Error())
	}
	out := m.snapshotLocked()
	m.mu.Unlock()
	return out, err
}

// CancelDownload requests cancellation of the active download.
// State transitions back to available/idle only after the download goroutine exits cleanly.
func (m *Manager) CancelDownload() {
	m.mu.Lock()
	if !m.downloading || m.state.State != model.UpdateDownloading {
		m.mu.Unlock()
		return
	}
	m.canceling = true
	cancel := m.cancel
	m.emitProgress("正在取消", 0, 0, 0)
	m.emitState()
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// Apply spawns the helper that replaces this application and restarts it.
func (m *Manager) Apply(ctx context.Context, currentExe string) error {
	m.mu.Lock()
	if m.downloading || m.discarding || m.state.State != model.UpdateReady {
		m.mu.Unlock()
		return fmt.Errorf("没有已下载的更新")
	}
	info := m.state.Latest
	version := m.state.StagedVersion
	m.state.State = model.UpdateApplying
	m.state.Error = ""
	m.emitState()
	m.mu.Unlock()

	staged, err := readStaged(m.dataDir)
	if err != nil {
		return m.failApply(err)
	}
	if info == nil || version == "" {
		return m.failApply(fmt.Errorf("更新元数据缺失"))
	}
	helper := filepath.Join(m.dataDir, "updates", version, helperBinaryName())
	if _, err := os.Stat(helper); err != nil {
		return m.failApply(fmt.Errorf("更新 helper 不存在：%w", err))
	}
	target, appPath, kind, err := resolveApplyTargets(currentExe)
	if err != nil {
		return m.failApply(err)
	}
	if strings.Contains(strings.ToLower(target), "apptranslocation") {
		return m.failApply(fmt.Errorf("应用正在 macOS 临时目录运行，请先移动到“应用程序”后再更新"))
	}
	if !writableDir(filepath.Dir(target)) {
		return m.failApply(fmt.Errorf("应用目录不可写，请手动下载新版本：%s", info.ReleaseURL))
	}
	logPath := filepath.Join(m.dataDir, "updates", "update.log")
	args := []string{
		"--apply-update",
		"--target", target,
		"--staged", staged.StagedBin,
		"--staged-app", staged.StagedApp,
		"--kind", kind,
		"--old-pid", fmt.Sprintf("%d", os.Getpid()),
		"--app-path", appPath,
		"--log", logPath,
	}
	if runtime.GOOS == "darwin" && kind == "app" {
		args = append(args, "--relaunch", appPath)
	} else {
		args = append(args, "--relaunch", target)
	}
	cmd := commandForHelper(helper, args...)
	if err := cmd.Start(); err != nil {
		return m.failApply(fmt.Errorf("启动更新 helper 失败：%w", err))
	}
	return nil
}

func (m *Manager) failApply(err error) error {
	m.mu.Lock()
	m.setState(model.UpdateError, err.Error())
	m.mu.Unlock()
	return err
}

// Discard removes a staged update before exposing available/idle state.
func (m *Manager) Discard() error {
	m.mu.Lock()
	if m.downloading || m.discarding || m.state.State == model.UpdateApplying {
		m.mu.Unlock()
		return fmt.Errorf("当前更新任务正在执行，无法放弃")
	}
	version := m.state.StagedVersion
	m.discarding = true
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.discarding = false
		m.mu.Unlock()
	}()

	if err := os.Remove(filepath.Join(m.dataDir, "updates", "staged.json")); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("清理暂存元数据失败：%w", err)
	}
	if version != "" {
		if err := os.RemoveAll(filepath.Join(m.dataDir, "updates", version)); err != nil {
			return fmt.Errorf("清理暂存目录失败：%w", err)
		}
	}

	m.mu.Lock()
	m.state.StagedVersion = ""
	m.state.Progress = nil
	m.state.Error = ""
	m.setState(m.restStateLocked(), "")
	m.mu.Unlock()
	return nil
}

func (m *Manager) cleanupOldStaging() {
	if !m.Enabled() {
		return
	}
	updatesDir := filepath.Join(m.dataDir, "updates")
	entries, err := os.ReadDir(updatesDir)
	if err != nil {
		return
	}
	staged, _ := readStaged(m.dataDir)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !isVersionDirName(name) {
			continue
		}
		if staged.Version != "" && ghrelease.CompareVersions(name, staged.Version) == 0 {
			continue
		}
		if ghrelease.CompareVersions(name, m.currentVersion) < 0 {
			_ = os.RemoveAll(filepath.Join(updatesDir, name))
		}
	}
}

func isVersionDirName(name string) bool {
	parts := strings.Split(strings.TrimPrefix(name, "v"), ".")
	if len(parts) < 2 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		for _, r := range p {
			if r < '0' || r > '9' {
				return false
			}
		}
	}
	return true
}

func (m *Manager) loadStaged() {
	if !m.Enabled() {
		return
	}
	staged, err := readStaged(m.dataDir)
	if err != nil {
		return
	}
	if staged.StagedBin == "" {
		return
	}
	if staged.Version != "" && ghrelease.CompareVersions(staged.Version, m.currentVersion) <= 0 {
		_ = os.Remove(filepath.Join(m.dataDir, "updates", "staged.json"))
		return
	}
	if _, err := os.Stat(staged.StagedBin); err != nil {
		return
	}
	if staged.Version != "" {
		helperPath := filepath.Join(m.dataDir, "updates", staged.Version, helperBinaryName())
		if _, err := os.Stat(helperPath); err != nil {
			return
		}
	}
	m.state.State = model.UpdateReady
	m.state.StagedVersion = staged.Version
	var info *model.UpdateInfo
	if cached, err := readCache(m.dataDir); err == nil {
		info = &cached.Latest
	}
	if info != nil {
		m.state.Latest = info
	}
}

func (m *Manager) loadCache() {
	cached, err := readCache(m.dataDir)
	if err != nil {
		return
	}
	if !m.Enabled() {
		return
	}
	m.state.CheckedAt = cached.CheckedAt
	m.state.Latest = &cached.Latest
	if m.state.State == model.UpdateReady || m.state.State == model.UpdateDisabled {
		return
	}
	if strings.TrimSpace(cached.Latest.Version) != "" {
		if ghrelease.CompareVersions(cached.Latest.Version, m.currentVersion) > 0 {
			m.state.State = model.UpdateAvailable
		}
	}
}

func (m *Manager) saveCacheLocked() {
	if m.state.Latest == nil {
		return
	}
	_ = writeJSON(filepath.Join(m.dataDir, "updates", "latest.json"), cachedRelease{
		CheckedAt: m.state.CheckedAt,
		Latest:    *m.state.Latest,
	})
}

func readCache(dataDir string) (cachedRelease, error) {
	var c cachedRelease
	data, err := os.ReadFile(filepath.Join(dataDir, "updates", "latest.json"))
	if err != nil {
		return c, err
	}
	err = json.Unmarshal(data, &c)
	return c, err
}

func readStaged(dataDir string) (stagedState, error) {
	var s stagedState
	data, err := os.ReadFile(filepath.Join(dataDir, "updates", "staged.json"))
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(data, &s)
	return s, err
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return platform.AtomicWriteFile(path, data, 0o600)
}

func resolveApplyTargets(currentExe string) (target, appPath, kind string, err error) {
	exe, err := os.Executable()
	if err != nil {
		return "", "", "", err
	}
	if strings.TrimSpace(currentExe) != "" {
		exe = currentExe
	}
	if runtime.GOOS == "darwin" {
		idx := strings.Index(exe, ".app/Contents/MacOS/")
		if idx < 0 {
			return "", "", "", fmt.Errorf("当前不是从 .app 包内运行，无法自动替换应用")
		}
		appPath = exe[:idx+len(".app")]
		return appPath, appPath, "app", nil
	}
	return exe, "", "binary", nil
}

func helperBinaryName() string {
	if runtime.GOOS == "windows" {
		return "helper.exe"
	}
	return "helper"
}

func writableDir(dir string) bool {
	f, err := os.CreateTemp(dir, ".npc-gui-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}
