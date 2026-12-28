package configgen

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"npc-gui/internal/model"
	"npc-gui/internal/platform"
)

const (
	maxExtraCommon   = 64 * 1024
	maxExtraSections = 128 * 1024
)

var (
	sectionRE = regexp.MustCompile(`^\[([^\[\]]+)\]$`)
	keyRE     = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
)

var coreKeys = map[string]bool{
	"server_addr": true, "conn_type": true, "vkey": true, "admit_key": true,
	"auto_reconnection": true, "dns_server": true, "local_ip": true,
	"proxy_url": true, "ntp_server": true, "ntp_interval": true,
	"disconnect_timeout": true, "basic_username": true, "basic_password": true,
	"web_username": true, "web_password": true, "crypt": true, "compress": true,
	"max_conn": true, "rate_limit": true, "flow_limit": true, "remark": true,
	"pprof_addr": true,
}

var validConnTypes = map[string]bool{
	"auto": true, "tcp": true, "tls": true, "kcp": true, "quic": true, "ws": true, "wss": true, "http": true, "https": true,
}

var validLogLevels = map[string]bool{
	"trace": true, "debug": true, "info": true, "warn": true, "error": true,
}

// Validate checks a profile before it is persisted or started.
func Validate(p model.Profile) model.OperationResult {
	fields := map[string]string{}
	warnings := []string{}

	if strings.TrimSpace(p.Name) == "" {
		fields["name"] = "请填写档案名称"
	}
	if len([]rune(p.Name)) > 64 {
		fields["name"] = "名称最多 64 个字符"
	}
	if strings.TrimSpace(p.Server) == "" {
		fields["server"] = "请填写服务端地址"
	} else if err := validateServer(p.Server); err != nil {
		fields["server"] = err.Error()
	} else if err := validateCandidate(p); err != nil {
		fields["server"] = err.Error()
	}
	if strings.TrimSpace(p.VKey) == "" {
		fields["vkey"] = "请填写 vkey"
	} else if strings.ContainsAny(p.VKey, "\r\n") {
		fields["vkey"] = "vkey 不能包含换行"
	}
	if p.ConnType == "" {
		fields["connType"] = "请选择连接方式"
	} else if !validConnTypes[strings.ToLower(p.ConnType)] {
		fields["connType"] = "连接方式必须是 auto/tcp/tls/kcp/quic/ws/wss/http/https"
	}
	if strings.ContainsAny(p.AdmitKey, "\r\n") {
		fields["admitKey"] = "admit_key 不能包含换行"
	}
	if strings.ContainsAny(p.Subprotocol, "\r\n") {
		fields["subprotocol"] = "subprotocol 不能包含换行"
	}
	if p.ProxyURL != "" {
		if err := validateProxyURL(p.ProxyURL); err != nil {
			fields["proxyUrl"] = err.Error()
		}
	}
	if p.LocalIP != "" {
		for _, item := range splitList(p.LocalIP) {
			if net.ParseIP(item) == nil && !isHostname(item) {
				warnings = append(warnings, "local_ip 不是标准 IP："+item)
			}
		}
	}
	if p.NTPInterval < 0 {
		fields["ntpInterval"] = "NTP 间隔不能为负数"
	}
	if p.DisconnectTimeout < 0 {
		fields["disconnectTimeout"] = "断线超时必须大于等于 0"
	}
	if p.MaxConn < 0 || p.RateLimit < 0 || p.FlowLimit < 0 || p.KeepAlive < 0 {
		fields["__limits"] = "连接/速率/流量/保活参数不能为负数"
	}
	if p.ProtoVersion != nil && (*p.ProtoVersion < 0 || *p.ProtoVersion > 32) {
		fields["protoVersion"] = "协议版本必须在 0-32 之间"
	}
	if p.LogLevel != "" && !validLogLevels[strings.ToLower(p.LogLevel)] {
		fields["logLevel"] = "日志等级必须是 trace/debug/info/warn/error"
	}
	if p.SkipTLSVerify {
		warnings = append(warnings, "已开启跳过 TLS 证书校验，仅建议在可信内网使用")
	}
	if p.DisableP2P {
		warnings = append(warnings, "已禁用 P2P，所有流量将走服务器中转")
	}

	if err := validateExtraCommon(p.ExtraCommon, coreKeys); err != nil {
		fields["extraCommon"] = err.Error()
	}
	if err := validateExtraSections(p.ExtraSections); err != nil {
		fields["extraSections"] = err.Error()
	}
	if len(fields) > 0 {
		return model.FieldResult(fields, warnings...)
	}
	return model.OKResult(warnings...)
}

func validateServer(server string) error {
	s := strings.TrimSpace(server)
	if s == "" {
		return fmt.Errorf("请填写服务端地址")
	}
	if strings.ContainsAny(s, " \t\r\n") {
		return fmt.Errorf("服务端地址不能包含空格或换行")
	}
	if strings.Contains(s, "://") {
		return fmt.Errorf("请填写 host:port，不要带协议前缀")
	}
	if _, rawQuery, ok := strings.Cut(s, "?"); ok {
		query, err := url.ParseQuery(rawQuery)
		if err != nil {
			return fmt.Errorf("服务端地址中的查询参数无效")
		}
		for name := range query {
			if isCredentialParam(name) {
				return fmt.Errorf("请将密钥填入独立的密钥字段，不要写入服务端地址")
			}
		}
	}
	if strings.Contains(s, ",") || strings.Contains(s, "，") {
		return fmt.Errorf("一个档案只能填写一个服务端，多个服务端请创建多个档案")
	}
	hostPart := s
	if i := strings.IndexByte(hostPart, '@'); i >= 0 {
		hostPart = hostPart[:i]
	}
	if i := strings.IndexByte(hostPart, '/'); i >= 0 {
		hostPart = hostPart[:i]
	}
	if hostPart == "" {
		return fmt.Errorf("服务端地址缺少主机")
	}
	if host, port, err := net.SplitHostPort(hostPart); err == nil {
		if host == "" {
			return fmt.Errorf("服务端地址缺少主机")
		}
		if n, err := strconv.Atoi(port); err != nil || n <= 0 || n > 65535 {
			return fmt.Errorf("端口必须在 1-65535 之间")
		}
	}
	return nil
}

func validateCandidate(profile model.Profile) error {
	kind := strings.ToLower(strings.TrimSpace(profile.ConnType))
	if kind != "auto" && profile.AdmitKey == "" && profile.Subprotocol == "" {
		return nil
	}
	if profile.AdmitKey != "" && kind != "auto" && kind != "http" && kind != "https" {
		return fmt.Errorf("admit_key 仅支持自动协商、HTTP 或 HTTPS 连接")
	}
	if profile.Subprotocol != "" && kind != "auto" && kind != "http" && kind != "https" && kind != "ws" && kind != "wss" {
		return fmt.Errorf("subprotocol 仅支持自动协商、HTTP、HTTPS 或 WebSocket 连接")
	}
	server := strings.TrimSpace(profile.Server)
	address, err := url.Parse(configServer(profile))
	if err != nil || address.User != nil || address.Hostname() == "" || address.Port() == "" || strings.ContainsAny(server, "?#|;") {
		return fmt.Errorf("launch 地址参数需要有效的 host:port 和可选路径")
	}
	if _, _, err := net.SplitHostPort(address.Host); err != nil {
		return fmt.Errorf("launch 地址需要有效的 host:port")
	}
	return nil
}

func isHostname(s string) bool {
	if len(s) == 0 || len(s) > 253 {
		return false
	}
	for _, part := range strings.Split(s, ".") {
		if part == "" || len(part) > 63 {
			return false
		}
		for _, r := range part {
			if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-') {
				return false
			}
		}
	}
	return true
}

func validateProxyURL(raw string) error {
	if strings.ContainsAny(raw, "\r\n") {
		return fmt.Errorf("代理地址不能包含换行")
	}
	if !strings.Contains(raw, "://") {
		if _, _, err := net.SplitHostPort(raw); err != nil {
			return fmt.Errorf("代理地址格式应为 socks5://user:pass@host:port 或 host:port")
		}
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("代理地址无法解析")
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "socks4", "socks4a", "socks5", "socks5h":
	default:
		return fmt.Errorf("代理协议仅支持 http/https/socks4/socks4a/socks5/socks5h")
	}
	if u.Host == "" {
		return fmt.Errorf("代理地址缺少主机")
	}
	return nil
}

func validateExtraCommon(raw string, reserved map[string]bool) error {
	if len(raw) > maxExtraCommon {
		return fmt.Errorf("[common] 扩展内容过大")
	}
	seen := map[string]bool{}
	for lineNo, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("第 %d 行缺少等号", lineNo+1)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" || !keyRE.MatchString(key) {
			return fmt.Errorf("第 %d 行的键名不合法", lineNo+1)
		}
		if reserved[key] {
			return fmt.Errorf("%s 由基础表单管理，不能在扩展 common 中重复设置", key)
		}
		if seen[key] {
			return fmt.Errorf("扩展 common 中重复的键：%s", key)
		}
		if strings.ContainsAny(value, "\r\n") {
			return fmt.Errorf("第 %d 行的值不能包含换行", lineNo+1)
		}
		seen[key] = true
	}
	return nil
}

func validateExtraSections(raw string) error {
	if len(raw) > maxExtraSections {
		return fmt.Errorf("扩展段落内容过大")
	}
	seen := map[string]bool{}
	inSection := false
	for lineNo, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			m := sectionRE.FindStringSubmatch(line)
			if m == nil {
				return fmt.Errorf("第 %d 行的段落头不合法", lineNo+1)
			}
			name := strings.TrimSpace(m[1])
			lower := strings.ToLower(name)
			if lower == "common" {
				return fmt.Errorf("[common] 由基础表单生成，不能在扩展段落中重复")
			}
			if strings.ContainsAny(name, "\r\n[]") {
				return fmt.Errorf("第 %d 行的段落名不合法", lineNo+1)
			}
			if seen[lower] {
				return fmt.Errorf("重复的段落名：[%s]", name)
			}
			seen[lower] = true
			inSection = true
			continue
		}
		if !inSection {
			return fmt.Errorf("第 %d 行不属于任何段落", lineNo+1)
		}
		key, _, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) == "" {
			return fmt.Errorf("第 %d 行缺少键值等号", lineNo+1)
		}
	}
	return nil
}

func splitList(v string) []string {
	v = strings.ReplaceAll(v, "，", ",")
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Generate renders the npc.conf content for a profile.
func Generate(p model.Profile) (string, error) {
	var b strings.Builder
	b.WriteString("# Generated by NPC GUI. Manual changes will be overwritten.\n")
	b.WriteString("[common]\n")
	writeKV(&b, "server_addr", configServer(p))
	writeKV(&b, "conn_type", strings.ToLower(strings.TrimSpace(p.ConnType)))
	writeKV(&b, "vkey", strings.TrimSpace(p.VKey))
	writeBool(&b, "auto_reconnection", p.AutoReconnection)
	if strings.TrimSpace(p.DNSServer) != "" {
		writeKV(&b, "dns_server", strings.TrimSpace(p.DNSServer))
	}
	if strings.TrimSpace(p.ProxyURL) != "" {
		writeKV(&b, "proxy_url", strings.TrimSpace(p.ProxyURL))
	}
	if strings.TrimSpace(p.LocalIP) != "" {
		writeKV(&b, "local_ip", strings.TrimSpace(p.LocalIP))
	}
	if strings.TrimSpace(p.NTPServer) != "" {
		writeKV(&b, "ntp_server", strings.TrimSpace(p.NTPServer))
	}
	if p.NTPInterval > 0 {
		writeKV(&b, "ntp_interval", strconv.Itoa(p.NTPInterval))
	}
	if p.DisconnectTimeout > 0 {
		writeKV(&b, "disconnect_timeout", strconv.Itoa(p.DisconnectTimeout))
	}
	if p.BasicUsername != "" {
		writeKV(&b, "basic_username", p.BasicUsername)
	}
	if p.BasicPassword != "" {
		writeKV(&b, "basic_password", p.BasicPassword)
	}
	if p.WebUsername != "" {
		writeKV(&b, "web_username", p.WebUsername)
	}
	if p.WebPassword != "" {
		writeKV(&b, "web_password", p.WebPassword)
	}
	if p.Crypt {
		writeBool(&b, "crypt", true)
	}
	if p.Compress {
		writeBool(&b, "compress", true)
	}
	if p.MaxConn > 0 {
		writeKV(&b, "max_conn", strconv.Itoa(p.MaxConn))
	}
	if p.RateLimit > 0 {
		writeKV(&b, "rate_limit", strconv.Itoa(p.RateLimit))
	}
	if p.FlowLimit > 0 {
		writeKV(&b, "flow_limit", strconv.Itoa(p.FlowLimit))
	}
	if p.Remark != "" {
		writeKV(&b, "remark", p.Remark)
	}
	if p.PprofAddr != "" {
		writeKV(&b, "pprof_addr", p.PprofAddr)
	}
	if strings.TrimSpace(p.ExtraCommon) != "" {
		b.WriteString("\n")
		b.WriteString(strings.TrimRight(strings.ReplaceAll(p.ExtraCommon, "\r\n", "\n"), "\n"))
		b.WriteString("\n")
	}
	if strings.TrimSpace(p.ExtraSections) != "" {
		b.WriteString("\n")
		b.WriteString(strings.TrimRight(strings.ReplaceAll(p.ExtraSections, "\r\n", "\n"), "\n"))
		b.WriteString("\n")
	}
	return b.String(), nil
}

func configServer(p model.Profile) string {
	server := strings.TrimSpace(p.Server)
	kind := strings.ToLower(strings.TrimSpace(p.ConnType))
	if kind != "auto" && p.AdmitKey == "" && p.Subprotocol == "" {
		return server
	}
	query := url.Values{}
	if p.AdmitKey != "" {
		query.Set("admit_key", strings.TrimSpace(p.AdmitKey))
	}
	if p.Subprotocol != "" {
		query.Set("subprotocol", strings.TrimSpace(p.Subprotocol))
	}
	server = kind + "://" + server
	if len(query) > 0 {
		server += "?" + query.Encode()
	}
	return server
}

func writeKV(b *strings.Builder, key, value string) {
	b.WriteString(key)
	b.WriteString("=")
	b.WriteString(value)
	b.WriteString("\n")
}

func writeBool(b *strings.Builder, key string, value bool) {
	writeKV(b, key, strconv.FormatBool(value))
}

// BuildArgs returns the npc invocation for a generated config.
func BuildArgs(p model.Profile, configPath, defaultLogLevel string) []string {
	level := strings.ToLower(strings.TrimSpace(p.LogLevel))
	if level == "" {
		level = strings.ToLower(strings.TrimSpace(defaultLogLevel))
	}
	if !validLogLevels[level] {
		level = "info"
	}
	args := []string{
		"-config=" + configPath,
		"-log=stdout",
		"-debug=false",
		"-log_color=false",
		"-log_level=" + level,
		"-disable_remote_update=true",
	}
	if p.ProtoVersion != nil {
		args = append(args, "-proto_version="+strconv.Itoa(*p.ProtoVersion))
	}
	if p.SkipTLSVerify {
		args = append(args, "-skip_verify=true")
	}
	if p.DisableP2P {
		args = append(args, "-disable_p2p=true")
	}
	if p.KeepAlive > 0 {
		args = append(args, "-keepalive="+strconv.Itoa(p.KeepAlive))
	}
	return args
}

// FormatCommand returns a display-only command string.
func FormatCommand(npcPath string, args []string) string {
	return platform.QuoteCommand(append([]string{npcPath}, args...))
}

// ConfigHash returns a stable hash of generated config content.
func ConfigHash(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// WriteConfig writes npc.conf atomically with 0600 permissions.
func WriteConfig(path, content string) error {
	if err := platform.EnsureDir(filepath.Dir(path)); err != nil {
		return err
	}
	return platform.AtomicWriteFile(path, []byte(content), 0o600)
}

// MaskSecrets masks secret values in a config preview.
func MaskSecrets(content string) string {
	maskKeys := []string{"vkey", "admit_key", "basic_password", "web_password", "proxy_url", "password", "secret", "fallback_secret"}
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "[") {
			continue
		}
		key, value, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(key, "\ufeff")))
		if key == "server_addr" {
			lines[i] = strings.SplitN(line, "=", 2)[0] + "=" + MaskServerSecrets(strings.TrimSpace(value))
			continue
		}
		for _, mk := range maskKeys {
			if key == mk {
				lines[i] = strings.SplitN(line, "=", 2)[0] + "=********"
				break
			}
		}
	}
	return strings.Join(lines, "\n")
}

func isCredentialParam(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "admit_key", "vkey":
		return true
	}
	return false
}

func MaskServerSecrets(server string) string {
	return sanitizeServer(server, "********")
}

func sanitizeServer(server, replacement string) string {
	base, rawQuery, hasQuery := strings.Cut(server, "?")
	if !hasQuery && !strings.Contains(server, "://") {
		return server
	}
	address := server
	if !strings.Contains(base, "://") {
		address = "npc://" + server
	}
	parsed, err := url.Parse(address)
	if err != nil || parsed.User != nil || parsed.Fragment != "" {
		return replacement
	}
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return replacement
	}
	changed := false
	for name := range query {
		if isCredentialParam(name) {
			changed = true
			if replacement == "" {
				query.Del(name)
			} else {
				query.Set(name, replacement)
			}
		}
	}
	if !changed {
		return server
	}
	if len(query) == 0 {
		return base
	}
	return base + "?" + query.Encode()
}

func WithoutSecrets(profile model.Profile) model.Profile {
	profile.VKey = ""
	profile.AdmitKey = ""
	profile.BasicPassword = ""
	profile.WebPassword = ""
	profile.Server = sanitizeServer(profile.Server, "")
	profile.ExtraCommon = MaskSecrets(profile.ExtraCommon)
	profile.ExtraSections = MaskSecrets(profile.ExtraSections)
	if strings.Contains(profile.ProxyURL, "@") {
		proxy, err := url.Parse(profile.ProxyURL)
		if err != nil || proxy.User == nil {
			profile.ProxyURL = ""
		} else {
			proxy.User = nil
			profile.ProxyURL = proxy.String()
		}
	}
	return profile
}

// Preview builds a config preview and launch command.
func Preview(p model.Profile, configPath, npcPath, defaultLogLevel string, reveal bool) (model.ConfigPreview, error) {
	content, err := Generate(p)
	if err != nil {
		return model.ConfigPreview{}, err
	}
	args := BuildArgs(p, configPath, defaultLogLevel)
	preview := content
	if !reveal {
		preview = MaskSecrets(content)
	}
	return model.ConfigPreview{
		Path:    configPath,
		Content: preview,
		Command: FormatCommand(npcPath, args),
	}, nil
}

// ReadConfig reads an existing generated config.
func ReadConfig(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// TokenizeCommand splits a pasted command while respecting quotes.
func TokenizeCommand(raw string) []string {
	raw = strings.NewReplacer(
		"\ufeff", "",
		"\u200b", "",
		"\u200c", "",
		"\u200d", "",
		"\u2060", "",
		"，", ",",
		"：", ":",
		"\u201c", "\"",
		"\u201d", "\"",
		"\u2018", "'",
		"\u2019", "'",
		"\u300c", "\"",
		"\u300d", "\"",
		"\u300e", "'",
		"\u300f", "'",
		"\uff0d", "-",
		"\u2013", "-",
		"\u2014", "-",
		"\uff1d", "=",
	).Replace(raw)
	var out []string
	var cur strings.Builder
	var quote rune
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for _, r := range raw {
		if quote != 0 {
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
			continue
		}
		switch {
		case r == '"' || r == '\'':
			quote = r
		case unicode.IsSpace(r):
			flush()
		default:
			cur.WriteRune(r)
		}
	}
	flush()
	return out
}

type parsedFlags struct {
	launches []string
	values   map[string]string
	order    []string
	ignored  []string
}

var flagAliases = map[string]string{
	"server": "server", "s": "server",
	"vkey": "vkey", "k": "vkey",
	"launch": "launch",
	"type":   "type", "t": "type",
	"proxy": "proxy", "local_ip": "local_ip",
	"dns_server": "dns_server", "ntp_server": "ntp_server",
	"ntp_interval": "ntp_interval", "disconnect_timeout": "disconnect_timeout",
	"auto_reconnect": "auto_reconnect", "proto_version": "proto_version",
	"skip_verify": "skip_verify", "disable_p2p": "disable_p2p",
	"keepalive": "keepalive", "log_level": "log_level",
	"config": "config",
}

var dockerValueFlags = map[string]bool{
	"add-host": true, "cap-add": true, "cap-drop": true, "cpus": true,
	"device": true, "entrypoint": true, "env": true, "env-file": true,
	"e": true, "h": true, "hostname": true, "label": true,
	"log-driver": true, "log-opt": true, "memory": true, "name": true,
	"net": true, "network": true, "p": true, "platform": true,
	"publish": true, "restart": true, "security-opt": true,
	"u": true, "user": true, "v": true, "volume": true,
	"w": true, "workdir": true,
}

func commandArguments(tokens []string) []string {
	if len(tokens) < 2 || !strings.EqualFold(tokens[1], "run") {
		return tokens
	}
	program := strings.ToLower(filepath.Base(strings.ReplaceAll(tokens[0], "\\", "/")))
	if program != "docker" && program != "docker.exe" {
		return tokens
	}
	for i := 2; i < len(tokens); i++ {
		token := tokens[i]
		if !strings.HasPrefix(token, "-") {
			return tokens[i+1:]
		}
		name, _, hasValue := strings.Cut(strings.TrimLeft(token, "-"), "=")
		if dockerValueFlags[name] && !hasValue && i+1 < len(tokens) {
			i++
		}
	}
	return nil
}

func parseFlags(tokens []string) parsedFlags {
	pf := parsedFlags{values: map[string]string{}}
	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		if !strings.HasPrefix(tok, "-") {
			continue
		}
		name, value, hasEquals := strings.Cut(strings.TrimLeft(tok, "-"), "=")
		name = strings.ReplaceAll(strings.ToLower(name), "-", "_")
		if name == "" {
			continue
		}
		canonical, ok := flagAliases[name]
		if !ok {
			if !keyRE.MatchString(name) {
				name = "未知参数"
			}
			pf.ignored = append(pf.ignored, name)
			continue
		}
		if value == "" && i+1 < len(tokens) {
			next := tokens[i+1]
			if next == "=" && i+2 < len(tokens) {
				value = tokens[i+2]
				i += 2
			} else if !strings.HasPrefix(next, "-") {
				value = next
				i++
			}
		}
		if value == "" && !hasEquals && (canonical == "skip_verify" || canonical == "disable_p2p" || canonical == "auto_reconnect") {
			value = "true"
		}
		if canonical == "config" {
			pf.ignored = append(pf.ignored, "config")
			continue
		}
		if canonical == "launch" {
			pf.launches = append(pf.launches, value)
			continue
		}
		pf.values[canonical] = value
		pf.order = append(pf.order, canonical)
	}
	return pf
}

func applyCommandOptions(profile *model.Profile, values map[string]string) error {
	for name, value := range values {
		switch name {
		case "server", "vkey", "type":
			continue
		}
		if strings.TrimSpace(value) == "" || strings.ContainsAny(value, "\r\n") {
			return fmt.Errorf("参数 -%s 缺少有效值", name)
		}
		switch name {
		case "proxy":
			if err := validateProxyURL(value); err != nil {
				return fmt.Errorf("参数 -proxy 无效：%s", err)
			}
			profile.ProxyURL = value
		case "local_ip":
			profile.LocalIP = value
		case "dns_server":
			profile.DNSServer = value
		case "ntp_server":
			profile.NTPServer = value
		case "log_level":
			profile.LogLevel = strings.ToLower(value)
			if !validLogLevels[profile.LogLevel] {
				return fmt.Errorf("参数 -log_level 无效")
			}
		case "ntp_interval", "disconnect_timeout", "keepalive", "proto_version":
			number, err := strconv.Atoi(value)
			if err != nil || number < 0 || (name == "proto_version" && number > 32) {
				return fmt.Errorf("参数 -%s 不是有效的整数或超出范围", name)
			}
			switch name {
			case "ntp_interval":
				profile.NTPInterval = number
			case "disconnect_timeout":
				profile.DisconnectTimeout = number
			case "keepalive":
				profile.KeepAlive = number
			case "proto_version":
				profile.ProtoVersion = &number
			}
		case "auto_reconnect", "skip_verify", "disable_p2p":
			enabled, err := strconv.ParseBool(value)
			if err != nil {
				return fmt.Errorf("参数 -%s 需要布尔值", name)
			}
			switch name {
			case "auto_reconnect":
				profile.AutoReconnection = enabled
			case "skip_verify":
				profile.SkipTLSVerify = enabled
			case "disable_p2p":
				profile.DisableP2P = enabled
			}
		}
	}
	return nil
}

func ignoredFlagWarnings(ignored []string) []string {
	seen := map[string]bool{}
	warnings := []string{}
	for _, name := range ignored {
		if seen[name] {
			continue
		}
		seen[name] = true
		switch name {
		case "config":
			warnings = append(warnings, "已忽略 -config：GUI 会为每个档案生成独立配置")
		case "log", "debug", "log_color", "log_path", "log_max_size", "log_max_days", "log_max_files", "log_compress":
			warnings = append(warnings, "已忽略日志相关参数：GUI 统一管理日志")
		default:
			warnings = append(warnings, "已忽略暂不支持导入的参数："+name)
		}
	}
	return warnings
}

// ParseCommand converts a pasted NPS launch command into profile candidates.
func ParseCommand(raw string) model.ImportPreview {
	result := model.ImportPreview{
		Candidates: []model.ImportCandidate{},
		Warnings:   []string{},
		Errors:     []string{},
	}
	trimmed := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(raw), "\ufeff\u200b\u200c\u200d\u2060"))
	tokens := []string{trimmed}
	if !strings.HasPrefix(strings.ToLower(trimmed), "npc://") {
		tokens = commandArguments(TokenizeCommand(raw))
	}
	if len(tokens) == 0 {
		result.Errors = append(result.Errors, "没有可解析的命令")
		return result
	}
	pf := parseFlags(tokens)
	if len(tokens) == 1 && strings.HasPrefix(strings.ToLower(tokens[0]), "npc://") {
		pf.launches = append(pf.launches, tokens[0])
	}
	if len(pf.launches) > 0 {
		for _, name := range []string{"server", "vkey", "type"} {
			if _, present := pf.values[name]; present {
				result.Errors = append(result.Errors, "请将 -launch 链接与旧版 -server、-vkey、-type 命令分开导入")
				return result
			}
		}
		candidates := make([]model.ImportCandidate, 0, len(pf.launches))
		launchWarnings := []string{}
		for _, link := range pf.launches {
			p, warnings, err := parseLaunchURI(link)
			if err != nil {
				result.Errors = append(result.Errors, err.Error())
				return result
			}
			if err := applyCommandOptions(&p, pf.values); err != nil {
				result.Errors = append(result.Errors, err.Error())
				return result
			}
			launchWarnings = append(launchWarnings, warnings...)
			candidates = append(candidates, model.ImportCandidate{Profile: p, Selected: true, Note: "解析自 npc:// launch 链接"})
		}
		launchWarnings = append(launchWarnings, ignoredFlagWarnings(pf.ignored)...)
		result.Candidates = candidates
		result.Warnings = append(result.Warnings, launchWarnings...)
		if len(result.Candidates) > 1 {
			result.Warnings = append(result.Warnings, fmt.Sprintf("检测到 %d 个 launch 链接，将拆分为独立档案", len(result.Candidates)))
		}
		return result
	}
	server := strings.TrimSpace(pf.values["server"])
	vkey := strings.TrimSpace(pf.values["vkey"])
	if server == "" || vkey == "" {
		message := "命令中缺少 -server 或 -vkey"
		if len(pf.order) > 0 {
			message += "（已识别参数：" + strings.Join(pf.order, "、") + "）"
		} else {
			message += "（未识别到以 - 开头的参数）"
		}
		result.Errors = append(result.Errors, message)
		return result
	}
	servers := splitList(server)
	vkeys := splitList(vkey)
	types := splitList(pf.values["type"])
	if len(types) == 0 {
		types = []string{"tcp"}
	}
	max := len(servers)
	if len(vkeys) > max {
		max = len(vkeys)
	}
	if len(types) > max {
		max = len(types)
	}
	if max == 0 {
		result.Errors = append(result.Errors, "命令中没有有效的服务端")
		return result
	}
	repeat := func(list []string) []string {
		if len(list) == 0 {
			return list
		}
		out := append([]string(nil), list...)
		for len(out) < max {
			out = append(out, out[len(out)-1])
		}
		return out
	}
	servers = repeat(servers)
	vkeys = repeat(vkeys)
	types = repeat(types)
	for len(servers) < max {
		servers = append(servers, "")
	}
	for len(vkeys) < max {
		vkeys = append(vkeys, "")
	}
	for len(types) < max {
		types = append(types, "tcp")
	}
	for i := 0; i < max; i++ {
		p := model.NewProfile()
		p.Server = strings.TrimSpace(servers[i])
		p.VKey = strings.TrimSpace(vkeys[i])
		p.ConnType = strings.ToLower(strings.TrimSpace(types[i]))
		if p.ConnType == "" {
			p.ConnType = "tcp"
		}
		p.Name = serverLabel(p.Server, i, max)
		if err := applyCommandOptions(&p, pf.values); err != nil {
			result.Errors = append(result.Errors, err.Error())
			return result
		}
		result.Candidates = append(result.Candidates, model.ImportCandidate{
			Profile:  p,
			Selected: true,
			Note:     fmt.Sprintf("服务端 %s", p.Server),
		})
	}
	if max > 1 {
		result.Warnings = append(result.Warnings, fmt.Sprintf("检测到 %d 个服务端，将拆分为 %d 个独立档案", max, max))
	}
	result.Warnings = append(result.Warnings, ignoredFlagWarnings(pf.ignored)...)
	return result
}

func parseLaunchURI(raw string) (model.Profile, []string, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) > 8<<10 {
		return model.Profile{}, nil, fmt.Errorf("launch URI 超过允许长度")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return model.Profile{}, nil, fmt.Errorf("launch URI 无法解析")
	}
	if !strings.EqualFold(u.Scheme, "npc") {
		return model.Profile{}, nil, fmt.Errorf("launch URI 协议必须是 npc://")
	}
	if u.User == nil || strings.TrimSpace(u.User.Username()) == "" {
		return model.Profile{}, nil, fmt.Errorf("launch URI 缺少 vkey")
	}
	if _, hasPassword := u.User.Password(); hasPassword {
		return model.Profile{}, nil, fmt.Errorf("launch URI 用户信息不能包含密码")
	}
	if u.Hostname() == "" || u.Port() == "" {
		return model.Profile{}, nil, fmt.Errorf("launch URI 缺少有效的 host:port")
	}
	if err := validateServer(u.Host); err != nil {
		return model.Profile{}, nil, fmt.Errorf("launch URI 服务端地址无效：%s", err.Error())
	}
	if strings.ContainsAny(u.User.Username(), "\r\n") {
		return model.Profile{}, nil, fmt.Errorf("launch URI vkey 不能包含换行")
	}

	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return model.Profile{}, nil, fmt.Errorf("launch URI 查询参数无效")
	}
	normalized := make(map[string][]string, len(query))
	for key, values := range query {
		key = strings.ToLower(strings.TrimSpace(key))
		normalized[key] = append(normalized[key], values...)
	}
	getSingle := func(key string) (string, error) {
		values := normalized[key]
		if len(values) > 1 {
			return "", fmt.Errorf("launch URI 参数 %s 重复", key)
		}
		if len(values) == 0 {
			return "", nil
		}
		if strings.ContainsAny(values[0], "\r\n") {
			return "", fmt.Errorf("launch URI 参数 %s 不能包含换行", key)
		}
		return strings.TrimSpace(values[0]), nil
	}

	protocol, err := getSingle("subprotocol")
	if err != nil {
		return model.Profile{}, nil, err
	}
	admitKey, err := getSingle("admit_key")
	if err != nil {
		return model.Profile{}, nil, err
	}
	rawType, err := getSingle("type")
	if err != nil {
		return model.Profile{}, nil, err
	}
	path := strings.NewReplacer(",", "%2C", ";", "%3B", "|", "%7C").Replace(u.EscapedPath())
	connType := strings.ToLower(rawType)
	warnings := []string{}
	if connType == "" {
		connType = "auto"
	} else if !validConnTypes[connType] {
		return model.Profile{}, nil, fmt.Errorf("launch URI 连接类型不受支持")
	}

	extraKeys := make([]string, 0, len(normalized))
	for key := range normalized {
		if key != "type" && key != "admit_key" && key != "subprotocol" && key != "name" {
			extraKeys = append(extraKeys, key)
		}
	}
	sort.Strings(extraKeys)
	for _, key := range extraKeys {
		if key == "" || !keyRE.MatchString(key) {
			return model.Profile{}, nil, fmt.Errorf("launch URI 包含无效参数名")
		}
		values := normalized[key]
		if len(values) > 1 {
			return model.Profile{}, nil, fmt.Errorf("launch URI 参数 %s 重复", key)
		}
		value := ""
		if len(values) > 0 {
			value = values[0]
		}
		if strings.ContainsAny(value, "\r\n") {
			return model.Profile{}, nil, fmt.Errorf("launch URI 参数 %s 不能包含换行", key)
		}
		warnings = append(warnings, "已忽略暂不支持导入的 launch URI 参数："+key)
	}

	server := (&url.URL{Host: u.Host}).String()
	server = strings.TrimPrefix(server, "//") + path
	p := model.NewProfile()
	p.Server = server
	p.VKey = u.User.Username()
	p.ConnType = connType
	p.AdmitKey = admitKey
	p.Subprotocol = protocol
	p.Name = serverLabel(server, 0, 1)
	if name, err := getSingle("name"); err != nil {
		return model.Profile{}, nil, err
	} else if name != "" {
		p.Name = name
	}
	if u.Fragment != "" {
		p.Name = u.Fragment
	}
	if strings.ContainsAny(p.Name+path, "\r\n") {
		return model.Profile{}, nil, fmt.Errorf("launch URI 名称或路径不能包含换行")
	}
	if err := validateCandidate(p); err != nil {
		return model.Profile{}, nil, err
	}
	return p, warnings, nil
}

func serverLabel(server string, index, total int) string {
	host := server
	if i := strings.IndexByte(host, '@'); i >= 0 {
		host = host[:i]
	}
	if i := strings.IndexByte(host, '/'); i >= 0 {
		host = host[:i]
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if host == "" {
		host = "NPS"
	}
	if total > 1 {
		return fmt.Sprintf("%s (%d)", host, index+1)
	}
	return host
}

// WriteCommand writes a display command to a file for export.
func WriteCommand(path, command string) error {
	return platform.AtomicWriteFile(path, []byte(command+"\n"), 0o600)
}
