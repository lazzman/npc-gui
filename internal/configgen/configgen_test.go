package configgen

import (
	"encoding/json"
	"strings"
	"testing"

	"npc-gui/internal/model"
)

func baseProfile() model.Profile {
	p := model.NewProfile()
	p.ID = "p1"
	p.Name = "公司跳板"
	p.Server = "nps.example.com:8024"
	p.VKey = "secret-vkey"
	p.ConnType = "tls"
	return p
}

func TestGenerateAndMask(t *testing.T) {
	p := baseProfile()
	p.ProxyURL = "socks5://user:pass@127.0.0.1:1080"
	p.LocalIP = "192.168.1.20"
	p.DisconnectTimeout = 30
	p.ExtraCommon = "max_conn=100"
	p.ExtraSections = "[tcp]\nmode=tcp\nserver_port=10000\ntarget_addr=127.0.0.1:8080"
	content, err := Generate(p)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	for _, want := range []string{
		"server_addr=nps.example.com:8024",
		"conn_type=tls",
		"vkey=secret-vkey",
		"proxy_url=socks5://user:pass@127.0.0.1:1080",
		"local_ip=192.168.1.20",
		"disconnect_timeout=30",
		"max_conn=100",
		"[tcp]",
		"server_port=10000",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("content missing %q:\n%s", want, content)
		}
	}
	masked := MaskSecrets(content)
	if strings.Contains(masked, "secret-vkey") {
		t.Errorf("masked config still contains vkey")
	}
	if strings.Contains(masked, "pass@127.0.0.1") {
		t.Errorf("masked config still contains proxy password")
	}
	if !strings.Contains(masked, "server_addr=nps.example.com:8024") {
		t.Errorf("masked config lost non-secret values")
	}
}

func TestMaskServerSecretsWhenAddressIsInvalid(t *testing.T) {
	secret := "demo-admit-secret"
	masked := MaskSecrets("server_addr=auto://edge.example.test:8024/ws%zz?admit_key=" + secret)
	if strings.Contains(masked, secret) {
		t.Fatalf("invalid server address leaked admission key: %s", masked)
	}

	maskedServer := MaskServerSecrets("edge.example.test:8024/ws?admit_key=" + secret)
	if strings.Contains(maskedServer, secret) {
		t.Fatalf("export server address leaked admission key: %s", maskedServer)
	}

	maskedUppercase := MaskServerSecrets("edge.example.test:8024/ws?ADMIT_KEY=" + secret)
	if strings.Contains(maskedUppercase, secret) {
		t.Fatalf("case-variant admission key was not masked: %s", maskedUppercase)
	}
}

func TestWithoutSecretsCleansLegacyAddressesAndNestedCredentials(t *testing.T) {
	profile := baseProfile()
	profile.VKey = "sensitive-client"
	profile.AdmitKey = "sensitive-access"
	profile.BasicPassword = "sensitive-basic"
	profile.WebPassword = "sensitive-web"
	profile.Server = "edge.example.test:8024/ws?%61DMIT_KEY=sensitive-old&admit_key=sensitive-more&vkey=sensitive-url&subprotocol=binary"
	profile.ProxyURL = "socks5://user:sensitive-proxy@proxy.example.test:1080"
	profile.ExtraCommon = "admit_key=sensitive-legacy\nother=value"
	profile.ExtraSections = "[demo]\npassword=sensitive-section"
	clean := WithoutSecrets(profile)
	encoded, err := json.Marshal(clean)
	if err != nil || strings.Contains(string(encoded), "sensitive-") {
		t.Fatal("secret-free profile JSON retained a credential")
	}
	if clean.Server != "edge.example.test:8024/ws?subprotocol=binary" || clean.ProxyURL != "socks5://proxy.example.test:1080" || !strings.Contains(clean.ExtraCommon, "other=value") {
		t.Fatal("safe profile fields must survive the export")
	}
	if profile.AdmitKey == "" || profile.VKey == "" || clean.Server == profile.Server {
		t.Fatal("export changed the saved profile")
	}
	for _, malformed := range []string{"edge.example.test:8024/ws%zz?admit_key=sensitive", "edge.example.test:8024/ws?admit_key=sensitive&bad=%ZZ"} {
		profile.Server = malformed
		if WithoutSecrets(profile).Server != "" || MaskServerSecrets(malformed) != "********" {
			t.Fatal("an unreadable server URL must not be included in a redacted export or preview")
		}
	}
}

func TestValidate(t *testing.T) {
	p := baseProfile()
	if res := Validate(p); !res.OK {
		t.Fatalf("valid profile rejected: %+v", res)
	}

	bad := p
	bad.Server = "a:1,b:2"
	if res := Validate(bad); res.OK || res.FieldErrors["server"] == "" {
		t.Fatalf("multi-server should be rejected: %+v", res)
	}

	bad = p
	bad.ConnType = "icmp"
	if res := Validate(bad); res.OK || res.FieldErrors["connType"] == "" {
		t.Fatalf("bad conn type should be rejected: %+v", res)
	}

	bad = p
	bad.ProxyURL = "ftp://example.com:21"
	if res := Validate(bad); res.OK || res.FieldErrors["proxyUrl"] == "" {
		t.Fatalf("bad proxy scheme should be rejected: %+v", res)
	}
}

func TestExtraConfigValidation(t *testing.T) {
	p := baseProfile()
	p.ExtraCommon = "server_addr=bad"
	if res := Validate(p); res.OK || res.FieldErrors["extraCommon"] == "" {
		t.Fatalf("reserved common key should fail: %+v", res)
	}

	p = baseProfile()
	p.ExtraCommon = "max_conn=1\nmax_conn=2"
	if res := Validate(p); res.OK || res.FieldErrors["extraCommon"] == "" {
		t.Fatalf("duplicate common key should fail: %+v", res)
	}

	p = baseProfile()
	p.ExtraSections = "[tcp]\nmode=tcp\n[tcp]\nmode=udp"
	if res := Validate(p); res.OK || res.FieldErrors["extraSections"] == "" {
		t.Fatalf("duplicate section should fail: %+v", res)
	}

	p = baseProfile()
	p.ExtraSections = "[common]\nserver_addr=x"
	if res := Validate(p); res.OK || res.FieldErrors["extraSections"] == "" {
		t.Fatalf("reserved [common] should fail: %+v", res)
	}

	p = baseProfile()
	p.ExtraSections = "mode=tcp"
	if res := Validate(p); res.OK || res.FieldErrors["extraSections"] == "" {
		t.Fatalf("sectionless line should fail: %+v", res)
	}
}

func TestBuildArgs(t *testing.T) {
	p := baseProfile()
	p.LogLevel = ""
	version := 3
	p.ProtoVersion = &version
	p.SkipTLSVerify = true
	p.DisableP2P = true
	p.KeepAlive = 20
	args := BuildArgs(p, "/tmp/npc.conf", "warn")
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"-config=/tmp/npc.conf",
		"-log=stdout",
		"-debug=false",
		"-log_color=false",
		"-log_level=warn",
		"-disable_remote_update=true",
		"-proto_version=3",
		"-skip_verify=true",
		"-disable_p2p=true",
		"-keepalive=20",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("args missing %q: %s", want, joined)
		}
	}
}

func TestTokenizeCommand(t *testing.T) {
	tokens := TokenizeCommand(`npc.exe install -server="a:1,b:2" -vkey='k1,k2' -type="tls,tcp"`)
	want := []string{"npc.exe", "install", "-server=a:1,b:2", "-vkey=k1,k2", "-type=tls,tcp"}
	if len(tokens) != len(want) {
		t.Fatalf("tokens = %#v, want %#v", tokens, want)
	}
	for i := range want {
		if tokens[i] != want[i] {
			t.Fatalf("token %d = %q, want %q", i, tokens[i], want[i])
		}
	}
}

func TestParseCommandMultiServer(t *testing.T) {
	raw := `npc.exe install -server="a.example.com:1,b.example.com:2" -vkey="k1,k2" -type="tls,tcp" -log=off -debug=false`
	preview := ParseCommand(raw)
	if len(preview.Errors) > 0 {
		t.Fatalf("ParseCommand errors: %v", preview.Errors)
	}
	if len(preview.Candidates) != 2 {
		t.Fatalf("candidates = %d, want 2", len(preview.Candidates))
	}
	if preview.Candidates[0].Profile.Server != "a.example.com:1" || preview.Candidates[0].Profile.ConnType != "tls" {
		t.Fatalf("unexpected first candidate: %+v", preview.Candidates[0])
	}
	if preview.Candidates[1].Profile.Server != "b.example.com:2" || preview.Candidates[1].Profile.ConnType != "tcp" {
		t.Fatalf("unexpected second candidate: %+v", preview.Candidates[1])
	}
	if len(preview.Warnings) == 0 {
		t.Fatalf("expected warnings for split and ignored flags")
	}
}

func TestParseCommandMissing(t *testing.T) {
	preview := ParseCommand("npc -server=a:1")
	if len(preview.Errors) == 0 {
		t.Fatalf("expected missing vkey error")
	}
}

func TestParseCommandChinesePunctuation(t *testing.T) {
	preview := ParseCommand("npc -server=127.0.0.1：8024 -vkey=abc")
	if len(preview.Errors) > 0 || len(preview.Candidates) != 1 {
		t.Fatalf("unexpected preview: %+v", preview)
	}
	if preview.Candidates[0].Profile.Server != "127.0.0.1:8024" {
		t.Fatalf("server = %q", preview.Candidates[0].Profile.Server)
	}
}
func TestParseCommandDotSlashNpc(t *testing.T) {
	raw := `./npc -server="198.51.100.10:30050" -vkey="test-vkey-value" -type="tcp"`
	preview := ParseCommand(raw)
	if len(preview.Errors) > 0 {
		t.Fatalf("errors: %v", preview.Errors)
	}
	if len(preview.Candidates) != 1 {
		t.Fatalf("candidates = %d, want 1", len(preview.Candidates))
	}
	p := preview.Candidates[0].Profile
	if p.Server != "198.51.100.10:30050" {
		t.Errorf("server = %q", p.Server)
	}
	if p.VKey != "test-vkey-value" {
		t.Errorf("vkey = %q", p.VKey)
	}
	if p.ConnType != "tcp" {
		t.Errorf("connType = %q", p.ConnType)
	}
	if p.Name != "198.51.100.10" {
		t.Errorf("name = %q", p.Name)
	}
}

func TestParseCommandCopiedFormatting(t *testing.T) {
	raw := "./npc －server＝“198.51.100.10:30050” -vkey＝“test-vkey-value” -type＝“tcp”"
	preview := ParseCommand(raw)
	if len(preview.Errors) > 0 {
		t.Fatalf("errors: %v", preview.Errors)
	}
	if len(preview.Candidates) != 1 {
		t.Fatalf("candidates = %d, want 1", len(preview.Candidates))
	}
	p := preview.Candidates[0].Profile
	if p.Server != "198.51.100.10:30050" || p.VKey != "test-vkey-value" || p.ConnType != "tcp" {
		t.Fatalf("unexpected profile: %+v", p)
	}
}

func TestParseCommandSpacedEquals(t *testing.T) {
	raw := `npc -server = "198.51.100.10:30050" -vkey "test-vkey-value" -type tcp`
	preview := ParseCommand(raw)
	if len(preview.Errors) > 0 {
		t.Fatalf("errors: %v", preview.Errors)
	}
	if len(preview.Candidates) != 1 || preview.Candidates[0].Profile.Server != "198.51.100.10:30050" {
		t.Fatalf("unexpected preview: %+v", preview)
	}
}

func TestParseCommandReturnsEmptyCollections(t *testing.T) {
	preview := ParseCommand(`./npc -server="198.51.100.10:30050" -vkey="test-vkey" -type="tcp"`)
	if preview.Candidates == nil || preview.Warnings == nil || preview.Errors == nil {
		t.Fatalf("collections must not be nil: %+v", preview)
	}
}

func TestParseCommandLaunchURIFormats(t *testing.T) {
	launch := `npc://client-vkey@edge.example.test:8024/ws?type=auto&subprotocol=binary&admit_key=test-admit-key`
	commands := []struct {
		name    string
		command string
	}{
		{name: "linux-relative", command: `./npc -launch="` + launch + `"`},
		{name: "bare-executable", command: `npc -launch="` + launch + `"`},
		{name: "windows-relative", command: `.\npc.exe -launch="` + launch + `"`},
		{name: "windows-executable", command: `npc.exe -launch="` + launch + `"`},
		{name: "windows-spaced-path", command: `& "C:\Program Files\NPS\npc.exe" -launch="` + launch + `"`},
		{name: "docker-equals-options", command: `docker run -d --restart=always --name npc --net=host duan2001/npc -launch="` + launch + `"`},
		{name: "docker-spaced-options", command: `docker run --restart always --name npc --network host --rm duan2001/npc -launch "` + launch + `"`},
		{name: "docker-tty-before-image", command: `docker run -t --rm -p 8024:8024 duan2001/npc -launch="` + launch + `"`},
	}
	for _, tc := range commands {
		t.Run(tc.name, func(t *testing.T) {
			preview := ParseCommand(tc.command)
			if len(preview.Errors) > 0 {
				t.Fatalf("ParseCommand() errors: %v", preview.Errors)
			}
			if len(preview.Candidates) != 1 {
				t.Fatalf("ParseCommand() candidates = %d, want 1", len(preview.Candidates))
			}
			p := preview.Candidates[0].Profile
			if p.Server != "edge.example.test:8024/ws" || p.VKey != "client-vkey" {
				t.Errorf("unexpected endpoint or vkey: %+v", p)
			}
			if p.ConnType != "auto" || p.AdmitKey != "test-admit-key" || p.Subprotocol != "binary" {
				t.Errorf("unexpected launch settings: %+v", p)
			}
			if p.Name != "edge.example.test" {
				t.Errorf("name = %q, want edge.example.test", p.Name)
			}
		})
	}
}

func TestParseLaunchAppliesCommonOptionsAndWarnsForUnknownFlags(t *testing.T) {
	preview := ParseCommand(`npc -proxy="socks5://user:pass@proxy.example.test:1080" -proto_version=3 -unknown=private-value -launch="npc://client-vkey@edge.example.test:8024/ws?type=auto"`)
	if len(preview.Errors) != 0 || len(preview.Candidates) != 1 {
		t.Fatalf("unexpected preview: %+v", preview)
	}
	profile := preview.Candidates[0].Profile
	if profile.ProxyURL != "socks5://user:pass@proxy.example.test:1080" || profile.ProtoVersion == nil || *profile.ProtoVersion != 3 {
		t.Fatalf("launch command options were dropped: %+v", profile)
	}
	if len(preview.Warnings) == 0 || strings.Contains(strings.Join(preview.Warnings, " "), "private-value") {
		t.Fatalf("expected a value-free warning for unknown option: %+v", preview.Warnings)
	}
}

func TestCommonOptionsApplyToEveryCandidate(t *testing.T) {
	const flags = " -local_ip 192.0.2.10 -ntp_server=ntp.example.test -ntp_interval=7 -disconnect_timeout=14 -keepalive=29 -auto_reconnect=false -skip_verify -disable_p2p=true -proto_version=0 -log_level=WARN -proxy=socks5://proxy.example.test:1080"
	for _, command := range []string{
		"docker run -t duan2001/npc -launch npc://first@edge.example.test:8024 --launch=npc://second@next.example.test:8024",
		"npc -server=edge.example.test:8024,next.example.test:8024 -vkey=first,second",
	} {
		preview := ParseCommand(command + flags)
		if len(preview.Errors) != 0 || len(preview.Candidates) != 2 {
			t.Fatal("expected two independent profiles")
		}
		for _, candidate := range preview.Candidates {
			profile := candidate.Profile
			if profile.DNSServer != model.NewProfile().DNSServer || profile.LocalIP != "192.0.2.10" || profile.NTPServer != "ntp.example.test" || profile.NTPInterval != 7 || profile.DisconnectTimeout != 14 || profile.KeepAlive != 29 || profile.AutoReconnection || !profile.SkipTLSVerify || !profile.DisableP2P || profile.ProtoVersion == nil || *profile.ProtoVersion != 0 || profile.LogLevel != "warn" || profile.ProxyURL != "socks5://proxy.example.test:1080" {
				t.Fatal("command option or DNS default lost during import")
			}
		}
	}
}

func TestInvalidCommonOptionsDoNotProduceCandidates(t *testing.T) {
	for _, option := range []string{
		"-proxy", "-proxy=ftp://private-value.example.test:123", "-proto_version=private-value", "-proto_version=33",
		"-keepalive=-1", "-ntp_interval=private-value", "-disconnect_timeout=private-value",
		"-skip_verify=private-value", "-disable_p2p=private-value", "-auto_reconnect=private-value", "-log_level=private-value",
	} {
		name, _, _ := strings.Cut(option, "=")
		for _, command := range []string{
			"npc -launch=npc://fixture@edge.example.test:8024 -launch=npc://another@next.example.test:8024 ",
			"npc -server=edge.example.test:8024 -vkey=fixture ",
		} {
			preview := ParseCommand(command + option)
			message := strings.Join(preview.Errors, " ")
			if len(preview.Candidates) != 0 || !strings.Contains(message, name) || strings.Contains(message, "private-value") {
				t.Errorf("expected a value-free error and no candidates for %s", name)
			}
		}
	}
}

func TestLaunchIPv6ZoneRemainsEscaped(t *testing.T) {
	preview := ParseCommand("npc://demo@[fe80::1%25eth0]:8024/ws?type=auto&admit_key=fixture")
	if len(preview.Candidates) != 1 || len(preview.Errors) != 0 {
		t.Fatal("valid scoped IPv6 address rejected")
	}
	profile := preview.Candidates[0].Profile
	if !Validate(profile).OK || configServer(profile) != "auto://[fe80::1%25eth0]:8024/ws?admit_key=fixture" {
		t.Fatal("scoped IPv6 address changed during import and generation")
	}
}

func TestParseDirectLaunchPreservesApostropheAndCommaPath(t *testing.T) {
	direct := ParseCommand("npc://client-vkey@edge.example.test:8024/team's/ws?type=auto")
	if len(direct.Errors) != 0 || len(direct.Candidates) != 1 || direct.Candidates[0].Profile.Server != "edge.example.test:8024/team's/ws" {
		t.Fatalf("direct launch path changed: %+v", direct)
	}

	comma := ParseCommand(`npc -launch="npc://client-vkey@edge.example.test:8024/ws,blue?type=auto&subprotocol=binary"`)
	if len(comma.Errors) != 0 || len(comma.Candidates) != 1 || comma.Candidates[0].Profile.Server != "edge.example.test:8024/ws%2Cblue" {
		t.Fatalf("comma in launch path was not preserved: %+v", comma)
	}
}

func TestGenerateNormalizesAutoConnectionType(t *testing.T) {
	profile := baseProfile()
	profile.ConnType = "AUTO"
	content, err := Generate(profile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(content, "server_addr=auto://nps.example.com:8024") {
		t.Fatalf("normalized auto server address missing: %s", content)
	}
}

func TestParseCommandLaunchURIRejectsInvalidInput(t *testing.T) {
	oversized := `npc -launch="npc://client-vkey@edge.example.test:8024/ws?note=` + strings.Repeat("x", 8<<10) + `"`
	cases := []struct {
		name    string
		command string
	}{
		{name: "empty", command: ""},
		{name: "whitespace", command: " \t\n "},
		{name: "non-command", command: "npc"},
		{name: "missing-launch-value", command: `npc -launch=`},
		{name: "wrong-scheme", command: `npc -launch="http://client-vkey@edge.example.test:8024/ws"`},
		{name: "missing-vkey", command: `npc -launch="npc://edge.example.test:8024/ws"`},
		{name: "missing-port", command: `npc -launch="npc://client-vkey@edge.example.test/ws"`},
		{name: "invalid-port", command: `npc -launch="npc://client-vkey@edge.example.test:port/ws"`},
		{name: "out-of-range-port", command: `npc -launch="npc://client-vkey@edge.example.test:65536/ws?type=auto"`},
		{name: "duplicate-query-key", command: `npc -launch="npc://client-vkey@edge.example.test:8024/ws?type=auto&type=ws"`},
		{name: "duplicate-case-insensitive-key", command: `npc -launch="npc://client-vkey@edge.example.test:8024/ws?type=auto&TYPE=ws"`},
		{name: "invalid-query-escape", command: `npc -launch="npc://client-vkey@edge.example.test:8024/ws?type=auto&bad=%xx"`},
		{name: "unsupported-type", command: `npc -launch="npc://client-vkey@edge.example.test:8024/ws?type=ftp"`},
		{name: "admit-key-with-tcp", command: `npc -launch="npc://client-vkey@edge.example.test:8024/ws?type=tcp&admit_key=test-admit-key"`},
		{name: "subprotocol-with-tcp", command: `npc -launch="npc://client-vkey@edge.example.test:8024/ws?type=tcp&subprotocol=binary"`},
		{name: "password-in-user-info", command: `npc -launch="npc://client-vkey:password@edge.example.test:8024/ws"`},
		{name: "newline-in-subprotocol", command: `npc -launch="npc://client-vkey@edge.example.test:8024/ws?subprotocol=binary%0aevil"`},
		{name: "newline-in-admit-key", command: `npc -launch="npc://client-vkey@edge.example.test:8024/ws?admit_key=test%0aevil"`},
		{name: "newline-in-vkey", command: `npc -launch="npc://badkey%0Avalue@edge.example.test:8024/ws?type=auto"`},
		{name: "mixed-launch-and-legacy", command: `npc -server=edge.example.test:8024 -vkey=legacy-key -launch="npc://client-vkey@edge.example.test:8024/ws"`},
		{name: "invalid-second-launch-is-atomic", command: `npc -launch="npc://client-vkey@edge.example.test:8024/ws" -launch="http://second-vkey@edge.example.test:8024/ws"`},
		{name: "oversized-launch", command: oversized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			preview := ParseCommand(tc.command)
			if len(preview.Errors) == 0 || len(preview.Candidates) != 0 {
				t.Errorf("ParseCommand() = %+v, want a clear error and no candidates", preview)
			}
		})
	}
}

func TestParseLaunchLinksPreserveEncodedKeysAndNames(t *testing.T) {
	preview := ParseCommand(`npc --launch 'npc://demo%2Ckey%40test@edge.example.test:8024/tunnel%2Fws?name=first&subprotocol=binary&admit_key=a%2Bb%3D#home' -launch=npc://second@next.example.test:8443/ws?type=wss`)
	if len(preview.Errors) != 0 || len(preview.Candidates) != 2 {
		t.Fatalf("unexpected preview: %+v", preview)
	}
	first := preview.Candidates[0].Profile
	second := preview.Candidates[1].Profile
	if first.Name != "home" || first.VKey != "demo,key@test" || first.Server != "edge.example.test:8024/tunnel%2Fws" || first.ConnType != "auto" || first.AdmitKey != "a+b=" {
		t.Fatalf("first launch profile lost a setting: %+v", first)
	}
	if second.Name != "next.example.test" || second.AdmitKey != "" || second.Subprotocol != "" || second.ConnType != "wss" {
		t.Fatalf("launch profiles share state: %+v", second)
	}
}

func TestParseCommandDirectLaunchURIAndLegacyCommandRemainSeparate(t *testing.T) {
	direct := ParseCommand(`npc://client-vkey@edge.example.test:8024/ws?type=auto`)
	if len(direct.Errors) != 0 || len(direct.Candidates) != 1 || direct.Candidates[0].Profile.ConnType != "auto" {
		t.Fatalf("direct launch URI was not recognized: %+v", direct)
	}
	preview := ParseCommand(`./npc -server=one.example.test:8024,two.example.test:8024 -vkey=secret-one,secret-two -type=tcp,tls`)
	if len(preview.Errors) != 0 || len(preview.Candidates) != 2 || preview.Candidates[1].Profile.VKey != "secret-two" || preview.Candidates[1].Profile.ConnType != "tls" {
		t.Fatalf("legacy import regressed: %+v", preview)
	}
}

func TestLaunchURIConfigRetainsCandidateOptions(t *testing.T) {
	preview := ParseCommand(`npc -launch="npc://client-vkey@edge.example.test:8024/ws?type=auto&subprotocol=binary&admit_key=test-admit-key"`)
	if len(preview.Errors) != 0 || len(preview.Candidates) != 1 {
		t.Fatalf("unexpected preview: %+v", preview)
	}
	p := preview.Candidates[0].Profile
	if result := Validate(p); !result.OK {
		t.Fatalf("launch profile rejected: %+v", result)
	}
	content, err := Generate(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"server_addr=auto://edge.example.test:8024/ws?admit_key=test-admit-key&subprotocol=binary",
		"conn_type=auto",
		"vkey=client-vkey",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("config missing %q: %s", want, content)
		}
	}
	masked := MaskSecrets(content)
	if strings.Contains(masked, "test-admit-key") || strings.Contains(masked, "client-vkey") {
		t.Errorf("preview leaks launch credentials: %s", masked)
	}
	if !strings.Contains(masked, "subprotocol=binary") {
		t.Errorf("preview lost non-secret candidate option: %s", masked)
	}
	args := strings.Join(BuildArgs(p, "npc.conf", "info"), " ")
	if strings.Contains(args, "test-admit-key") || strings.Contains(args, "client-vkey") {
		t.Errorf("credentials leaked into argv: %s", args)
	}
}
