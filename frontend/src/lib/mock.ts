import type {
  Backend,
  BinaryInfo,
  BinaryResult,
  Bootstrap,
  ConfigPreview,
  ImportCandidate,
  ImportPreview,
  LogEntry,
  LogPage,
  OperationResult,
  Profile,
  ProfileSaveResult,
  ProfilesSaveResult,
  RuntimeInfo,
  Settings,
  SettingsSaveResult,
  StringResult,
  UpdateActionResult,
  UpdateInfo,
  UpdateStateInfo,
  UpdateStateResult,
} from "./types";
import { clone, emptyProfile } from "./types";
import { mockEmit } from "./mockBus";

const now = Date.now();
const sleep = (ms: number) =>
  new Promise<void>((resolve) => setTimeout(resolve, ms));
const ok = (warnings: string[] = []): OperationResult => ({
  ok: true,
  warnings,
});
const fail = (message: string, code = "mock"): OperationResult => ({
  ok: false,
  code,
  message,
});

function id(prefix = "demo"): string {
  return prefix + "-" + Math.random().toString(36).slice(2, 8);
}

const profiles: Profile[] = [
  {
    id: "demo-hq",
    name: "公司跳板",
    server: "nps.example.com:8024",
    vkey: "8f3c2a91d7e04b5c",
    connType: "tls",
    dnsServer: "8.8.8.8",
    ntpInterval: 5,
    autoReconnection: true,
    disconnectTimeout: 30,
    autoStart: true,
    logLevel: "info",
    remark: "办公区出口",
    createdAt: now - 86400000 * 12,
    updatedAt: now - 3600000,
  },
  {
    id: "demo-home",
    name: "家庭 NAS",
    server: "home.example.net:8024",
    vkey: "a1b2c3d4e5f60718",
    connType: "ws",
    dnsServer: "8.8.8.8",
    ntpInterval: 5,
    autoReconnection: true,
    disconnectTimeout: 30,
    logLevel: "info",
    remark: "群晖 DSM 反向代理",
    createdAt: now - 86400000 * 5,
    updatedAt: now - 7200000,
  },
  {
    id: "demo-lab",
    name: "测试环境",
    server: "lab.example.org:9100",
    vkey: "9988776655443322",
    connType: "kcp",
    dnsServer: "1.1.1.1",
    ntpInterval: 5,
    autoReconnection: true,
    disconnectTimeout: 15,
    logLevel: "debug",
    createdAt: now - 86400000 * 2,
    updatedAt: now - 1800000,
  },
];

const runtimes: Record<string, RuntimeInfo> = {
  "demo-hq": {
    profileId: "demo-hq",
    state: "online",
    pid: 4821,
    startedAt: now - 754000,
    onlineSince: now - 748000,
    lastLogAt: now - 12000,
    reconnects: 1,
    binaryVersion: "0.34.10",
    pendingRestart: false,
  },
  "demo-home": {
    profileId: "demo-home",
    state: "stopped",
    reconnects: 0,
    pendingRestart: false,
  },
  "demo-lab": {
    profileId: "demo-lab",
    state: "error",
    reconnects: 3,
    lastError: "Failed to connect: dial tcp 10.0.0.9:9100: i/o timeout",
    pendingRestart: true,
  },
};

const logs: Record<string, LogEntry[]> = {
  "demo-hq": [
    logEntry(
      "demo-hq",
      "info",
      "Loading configuration file /Users/demo/Library/Application Support/npc-gui/profiles/demo-hq/npc.conf successfully",
    ),
    logEntry(
      "demo-hq",
      "info",
      "the version of client is 0.34.10, the core version of client is 0.34.0",
    ),
    logEntry(
      "demo-hq",
      "info",
      "Successful connection with server nps.example.com:8024",
    ),
    logEntry("demo-hq", "info", "web access login username:user password:demo"),
    logEntry(
      "demo-hq",
      "info",
      "P2P local port 2000: punched public path public.example.com:39012 -> 10.0.0.12:2000",
    ),
    logEntry(
      "demo-hq",
      "warn",
      "P2P direct path unavailable, falling back to secret relay",
    ),
    logEntry("demo-hq", "info", "tunnel ready: 4 hosts, 2 tasks"),
  ],
  "demo-home": [logEntry("demo-home", "info", "Client closed!")],
  "demo-lab": [
    logEntry(
      "demo-lab",
      "info",
      "Start server: lab.example.org:9100 vkey: 9988**** type: kcp",
    ),
    logEntry(
      "demo-lab",
      "error",
      "Failed to connect: dial tcp 10.0.0.9:9100: i/o timeout",
    ),
    logEntry(
      "demo-lab",
      "warn",
      "The connection server failed and will be reconnected in five seconds.",
    ),
    logEntry(
      "demo-lab",
      "error",
      "The connection server failed and will be reconnected in five seconds, error dial tcp 10.0.0.9:9100: i/o timeout",
    ),
  ],
};

for (const list of Object.values(logs)) {
  list.forEach((entry, index) => {
    entry.seq = index + 1;
  });
}

// Optional dev-only stress fixture (?mockLogs=25000) for benchmarking 50k-row virtual scrolling & radar rail
const mockStressCount = (() => {
  if (typeof window === "undefined") return 0;
  const raw = new URLSearchParams(window.location.search).get("mockLogs");
  const parsed = raw ? Number(raw) : 0;
  if (!Number.isFinite(parsed) || parsed <= 0) return 0;
  return Math.min(50_000, Math.floor(parsed));
})();

if (mockStressCount > 0) {
  const templates: Array<{ level: string; text: (i: number) => string }> = [
    {
      level: "debug",
      text: (i) =>
        `bridge keepalive ack seq=${i} rtt=${(12 + (i % 19)).toFixed(1)}ms stream=tls://nps.example.com:8024`,
    },
    {
      level: "info",
      text: (i) =>
        `tunnel mux frame dispatched id=${i} host=api-${i % 8}.internal.example:443 bytes=${256 + (i % 4096)}`,
    },
    {
      level: "info",
      text: (i) =>
        `P2P local port ${2000 + (i % 24)}: verified public path public.example.com:${39000 + (i % 400)} -> 10.0.0.12:${2000 + (i % 24)} (chunk ${i})`,
    },
    {
      level: "warn",
      text: (i) =>
        `P2P direct path degraded at tick=${i}, switching to encrypted relay fallback (jitter=${85 + (i % 60)}ms)`,
    },
    {
      level: "error",
      text: (i) =>
        `Failed to connect: dial tcp 10.0.0.9:9100: i/o timeout while renewing bridge session #${i} — retrying with exponential backoff`,
    },
  ];
  const baseTs = now - mockStressCount * 1000;
  const generated: LogEntry[] = [];
  for (let i = 1; i <= mockStressCount; i++) {
    // Realistic distribution: mostly debug/info, occasional warn clusters, sparse error bursts
    let tplIdx = i % 3 === 0 ? 0 : i % 2 === 0 ? 1 : 2;
    const mod = i % 900;
    if (mod >= 420 && mod <= 426) tplIdx = 3;
    if (mod === 710 || mod === 711 || mod === 714) tplIdx = 4;
    if (i === Math.floor(mockStressCount * 0.25)) tplIdx = 4;
    if (i === Math.floor(mockStressCount * 0.68)) tplIdx = 4;
    const tpl = templates[tplIdx];
    generated.push({
      seq: i,
      profileId: "demo-hq",
      time: baseTs + i * 1000,
      level: tpl.level,
      text: tpl.text(i),
    });
  }
  logs["demo-hq"] = generated;
}

let seq = Object.fromEntries(
  Object.entries(logs).map(([k, v]) => [k, v.length]),
) as Record<string, number>;

function logEntry(
  profileId: string,
  level: string,
  text: string,
  timestamp = Date.now(),
): LogEntry {
  return { seq: 0, profileId, time: timestamp, level, text };
}

function nextEntry(profileId: string, level: string, text: string): LogEntry {
  seq[profileId] = (seq[profileId] ?? 0) + 1;
  return { seq: seq[profileId], profileId, time: Date.now(), level, text };
}

const timers = new Map<string, number>();

function emitState(profileId: string): void {
  const runtime = runtimes[profileId];
  if (runtime) mockEmit("runtime:state", clone(runtime));
}

function emitLog(profileId: string, level: string, text: string): void {
  const entry = nextEntry(profileId, level, text);
  const list = logs[profileId] ?? [];
  list.push(entry);
  if (list.length > 5000) list.splice(0, list.length - 5000);
  logs[profileId] = list;
  const page: LogPage = {
    profileId,
    entries: [entry],
    lastSeq: entry.seq,
    truncated: false,
  };
  mockEmit("runtime:logs", page);
}

function setState(profileId: string, patch: Partial<RuntimeInfo>): void {
  const base = runtimes[profileId] ?? {
    profileId,
    state: "stopped",
    reconnects: 0,
    pendingRestart: false,
  };
  runtimes[profileId] = { ...base, ...patch };
  emitState(profileId);
}

function startTimer(profileId: string): void {
  clearTimer(profileId);
  const timer = window.setInterval(() => {
    const runtime = runtimes[profileId];
    if (!runtime || runtime.state !== "online") return;
    const messages = [
      "bridge ping ok",
      "P2P path healthy, fallback not required",
      "tunnel keepalive acknowledged",
      "received 1.2 KiB on tunnel",
    ];
    emitLog(
      profileId,
      "debug",
      messages[Math.floor(Math.random() * messages.length)],
    );
  }, 9000);
  timers.set(profileId, timer);
}

function clearTimer(profileId: string): void {
  const timer = timers.get(profileId);
  if (timer) {
    window.clearInterval(timer);
    timers.delete(profileId);
  }
}

async function startProfile(idValue: string): Promise<OperationResult> {
  const profile = profiles.find((p) => p.id === idValue);
  if (!profile) return fail("档案不存在");
  const runtime = runtimes[idValue];
  if (
    runtime &&
    ["starting", "running", "online", "reconnecting", "stopping"].includes(
      runtime.state,
    )
  ) {
    return fail("该档案已经在运行", "already_running");
  }
  setState(idValue, {
    state: "starting",
    pid: Math.floor(4000 + Math.random() * 2000),
    startedAt: Date.now(),
    lastError: "",
    pendingRestart: false,
  });
  emitLog(
    idValue,
    "info",
    "Start server: " + profile.server + " type: " + profile.connType,
  );
  emitLog(idValue, "info", "Loading configuration file npc.conf successfully");
  const pid = runtimes[idValue]?.pid;
  window.setTimeout(() => {
    if (runtimes[idValue]?.state !== "starting") return;
    setState(idValue, { state: "running", pid, onlineSince: 0 });
    emitLog(idValue, "info", "connecting to bridge ...");
  }, 500);
  window.setTimeout(() => {
    if (runtimes[idValue]?.state !== "running") return;
    setState(idValue, { state: "online", onlineSince: Date.now() });
    emitLog(
      idValue,
      "info",
      "Successful connection with server " + profile.server,
    );
    emitLog(idValue, "info", "web access login username:user password:demo");
    startTimer(idValue);
  }, 1300);
  return ok();
}

async function stopProfile(idValue: string): Promise<OperationResult> {
  const runtime = runtimes[idValue];
  if (!runtime || runtime.state === "stopped") return ok();
  clearTimer(idValue);
  setState(idValue, { state: "stopping" });
  emitLog(idValue, "info", "Client closed!");
  await sleep(300);
  setState(idValue, {
    state: "stopped",
    pid: 0,
    startedAt: 0,
    onlineSince: 0,
    lastError: "",
    pendingRestart: false,
  });
  return ok();
}

let binary: BinaryInfo = {
  path: "/usr/local/bin/npc",
  version: "0.34.10",
  coreVersion: "0.34.0",
  source: "PATH",
  sha256: "b640c2a499a78ab106ba361e068391566ad2b5f8cb4dba009a8a8697171a8311",
  managed: false,
};

const updateInfo: UpdateInfo = {
  version: "0.2.0",
  tag: "v0.2.0",
  name: "NPC 客户端 v0.2.0",
  notes:
    "新增\n- 客户端自我更新与失败回滚\n- 日志搜索与导出\n- 更稳定的进程退出处理\n\n修复\n- 修复 macOS 应用包内二进制路径识别\n- 修复多档案同时停止时的状态错乱",
  releaseUrl: "https://github.com/example/npc-gui/releases/tag/v0.2.0",
  assetName: "npc-gui_0.2.0_darwin_arm64.app.zip",
  assetSize: 18_700_000,
  downloadUrl:
    "https://github.com/example/npc-gui/releases/download/v0.2.0/npc-gui_0.2.0_darwin_arm64.app.zip",
  sha256: "7d3f0c4b2f0f3d9a6e2a5b1c8d7e6f5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d9e",
  publishedAt: now - 3600000 * 7,
};

let mockUpdateSeq = 1;
let mockActiveDownloadId = 0;
let mockCanceledRunId = 0;

let updateState: UpdateStateInfo = {
  seq: mockUpdateSeq,
  state: "available",
  currentVersion: "0.1.0",
  latest: updateInfo,
  checkedAt: now - 120000,
  canDownload: true,
};

const settings: Settings = {
  npcBinaryPath: binary.path,
  autoCheckUpdates: true,
  theme: "system",
  locale: "zh-CN",
  defaultLogLevel: "info",
  maxLogLines: Math.max(5000, mockStressCount),
  confirmOnQuit: true,
  logToDisk: true,
  launchAtLogin: false,
  trayEnabled: true,
  minimizeToTray: true,
  notifications: true,
};

const appInfo = {
  productName: "NPC 客户端",
  version: "0.1.0",
  commit: "mock",
  buildDate: "2026-10-31T08:00:00+08:00",
  repo: "example/npc-gui",
  os: "darwin",
  arch: "arm64",
  updateEnabled: true,
  dataDir: "/Users/demo/Library/Application Support/npc-gui",
};

function bootstrap(): Bootstrap {
  return clone({
    app: appInfo,
    profiles,
    runtimes: Object.values(runtimes),
    settings,
    binary,
    binaryCandidates: [binary],
    update: updateState,
    warnings: [],
    firstRun: false,
  });
}

function mockConfig(profile: Profile, reveal = false): string {
  const vkey = reveal ? profile.vkey : "********";
  let server = reveal ? profile.server : profile.server.split("?")[0];
  if (profile.connType === "auto" || profile.admitKey || profile.subprotocol) {
    const query = new URLSearchParams();
    if (profile.admitKey)
      query.set("admit_key", reveal ? profile.admitKey : "********");
    if (profile.subprotocol) query.set("subprotocol", profile.subprotocol);
    server =
      profile.connType +
      "://" +
      server +
      (query.size ? "?" + query.toString() : "");
  }
  return [
    "# Generated by NPC GUI. Manual changes will be overwritten.",
    "[common]",
    "server_addr=" + server,
    "conn_type=" + profile.connType,
    "vkey=" + vkey,
    "dns_server=" + (profile.dnsServer || "8.8.8.8"),
    "auto_reconnection=" + String(profile.autoReconnection),
  ].join("\n");
}

function mockCommandProfile(values: Record<string, string>): Profile {
  const profile = emptyProfile();
  profile.createdAt = profile.updatedAt = 0;
  profile.proxyUrl = values.proxy;
  profile.localIp = values.local_ip;
  profile.dnsServer = values.dns_server || profile.dnsServer;
  profile.ntpServer = values.ntp_server;
  profile.logLevel = values.log_level?.toLowerCase() || profile.logLevel;
  for (const [flag, field] of [
    ["proto_version", "protoVersion"],
    ["ntp_interval", "ntpInterval"],
    ["keepalive", "keepalive"],
    ["disconnect_timeout", "disconnectTimeout"],
  ] as const) {
    if (!(flag in values)) continue;
    const number = Number(values[flag]);
    if (
      !/^\d+$/.test(values[flag]) ||
      !Number.isSafeInteger(number) ||
      (flag === "proto_version" && number > 32)
    )
      throw new Error("参数无效：-" + flag);
    profile[field] = number;
  }
  for (const [flag, field] of [
    ["auto_reconnect", "autoReconnection"],
    ["skip_verify", "skipTlsVerify"],
    ["disable_p2p", "disableP2p"],
  ] as const) {
    if (!(flag in values)) continue;
    if (!/^(1|0|t|f|true|false)$/i.test(values[flag]))
      throw new Error("参数无效：-" + flag);
    profile[field] = /^(1|t|true)$/i.test(values[flag]);
  }
  return profile;
}

function parseImport(raw: string): ImportPreview {
  const tokens: string[] = [];
  let current = "";
  let quote = "";
  for (const ch of raw.replace(/，/g, ",").replace(/：/g, ":")) {
    if (quote) {
      if (ch === quote) quote = "";
      else current += ch;
    } else if (ch === '"' || ch === "'") {
      quote = ch;
    } else if (/\s/.test(ch)) {
      if (current) {
        tokens.push(current);
        current = "";
      }
    } else {
      current += ch;
    }
  }
  if (current) tokens.push(current);
  const values: Record<string, string> = Object.create(null);
  const launches: string[] = [];
  if (/^npc:\/\//i.test(raw.trim())) launches.push(raw.trim());
  else if (tokens.length === 1 && /^npc:\/\//i.test(tokens[0]))
    launches.push(tokens[0]);
  const docker = /^docker(?:\.exe)?$/i.test(tokens[0]) && tokens[1] === "run";
  for (let i = 0; i < tokens.length; i++) {
    const token = tokens[i];
    if (!token.startsWith("-")) continue;
    const clean = token.replace(/^-+/, "");
    const eq = clean.indexOf("=");
    const name = (eq < 0 ? clean : clean.slice(0, eq))
      .replace(/-/g, "_")
      .toLowerCase();
    if (docker && name === "t" && !launches.length) continue;
    let value = eq < 0 ? "" : clean.slice(eq + 1);
    if (!value && tokens[i + 1] === "=" && tokens[i + 2]) {
      value = tokens[i + 2];
      i += 2;
    } else if (!value && tokens[i + 1] && !tokens[i + 1].startsWith("-")) {
      value = tokens[++i];
    } else if (
      eq < 0 &&
      ["auto_reconnect", "skip_verify", "disable_p2p"].includes(name)
    ) {
      value = "true";
    }
    if (name === "launch") launches.push(value);
    else values[name] = value;
  }
  let defaults: Profile;
  try {
    defaults = mockCommandProfile(values);
  } catch (error) {
    return {
      candidates: [],
      warnings: [],
      errors: [error instanceof Error ? error.message : "命令参数无效"],
    };
  }
  if (launches.length) {
    try {
      if (
        ["server", "s", "vkey", "k", "type", "t"].some((name) => name in values)
      )
        throw new Error("请将 -launch 链接与旧版连接参数分开导入");
      const candidates: ImportCandidate[] = [];
      const warnings: string[] = [];
      for (const launch of launches) {
        if (new TextEncoder().encode(launch).length > 8192)
          throw new Error("launch 链接超过允许长度");
        if (/%(?![0-9a-f]{2})|[\r\n]/i.test(launch))
          throw new Error("launch 链接格式无效");
        const url = new URL(launch);
        if (
          url.protocol !== "npc:" ||
          !url.username ||
          url.password ||
          !url.hostname ||
          !url.port ||
          Number(url.port) < 1 ||
          Number(url.port) > 65535
        ) {
          throw new Error("launch 链接缺少 vkey 或 host:port");
        }
        const query = new Map<string, string[]>();
        for (const [key, value] of url.searchParams.entries()) {
          const normalized = key.toLowerCase().trim();
          if (
            !/^[a-z0-9_.-]+$/.test(normalized) ||
            query.has(normalized) ||
            /[\r\n]/.test(value)
          )
            throw new Error("launch 链接参数无效或重复");
          query.set(normalized, [value]);
        }
        const getSingle = (key: string): string => {
          const values = query.get(key) ?? [];
          if (values.length > 1 || (values[0] && /[\r\n]/.test(values[0])))
            throw new Error("launch 链接参数无效：" + key);
          return values[0]?.trim() ?? "";
        };
        const type = (getSingle("type") || "auto").toLowerCase();
        if (
          ![
            "auto",
            "tcp",
            "tls",
            "kcp",
            "quic",
            "ws",
            "wss",
            "http",
            "https",
          ].includes(type)
        )
          throw new Error("launch 链接的连接方式不受支持");
        const vkey = decodeURIComponent(url.username);
        if (!vkey.trim()) throw new Error("launch 链接缺少 vkey");
        const admitKey = getSingle("admit_key") || undefined;
        const subprotocol = getSingle("subprotocol") || undefined;
        if (admitKey && !["auto", "http", "https"].includes(type))
          throw new Error("当前连接方式不支持准入密钥");
        if (
          subprotocol &&
          !["auto", "http", "https", "ws", "wss"].includes(type)
        )
          throw new Error("当前连接方式不支持子协议");
        if (
          [vkey, admitKey, subprotocol].some(
            (value) => value && /[\r\n]/.test(value),
          )
        )
          throw new Error("launch 链接包含无效换行");
        warnings.push(
          ...[...query.keys()]
            .filter(
              (key) =>
                !["type", "admit_key", "subprotocol", "name"].includes(key),
            )
            .map((key) => "已忽略暂不支持导入的 launch URI 参数：" + key),
        );
        const path = launch.match(/^npc:\/\/[^/?#]+(\/[^?#]*)?/i)?.[1] ?? "";
        const name =
          decodeURIComponent(url.hash.slice(1)) ||
          getSingle("name") ||
          url.hostname;
        if (!name.trim() || /[\r\n]/.test(name) || Array.from(name).length > 64)
          throw new Error("launch 链接中的档案名称无效");
        const profile = {
          ...defaults,
          name,
          server: url.host + path.replace(/[,;|]/g, encodeURIComponent),
          vkey,
          connType: type,
          admitKey,
          subprotocol,
          createdAt: 0,
          updatedAt: 0,
          autoStart: false,
        };
        if (
          (admitKey || subprotocol) &&
          !/^([^/]+):([0-9]+)(?:\/.*)?$/.test(profile.server)
        )
          throw new Error("launch 地址需要使用 host:port 和可选路径");
        candidates.push({
          profile,
          selected: true,
          note: "解析自 launch 链接",
        });
      }
      if (candidates.length > 1)
        warnings.push("检测到多个 launch 链接，将拆分为独立档案");
      return { candidates, warnings, errors: [] };
    } catch (error) {
      return {
        candidates: [],
        warnings: [],
        errors: [
          error instanceof Error && error.name === "Error"
            ? error.message
            : "launch 链接无法解析",
        ],
      };
    }
  }
  const server = values.server || values.s;
  const vkey = values.vkey || values.k;
  if (!server || !vkey) {
    return {
      candidates: [],
      warnings: [],
      errors: ["命令中缺少 -server 或 -vkey"],
    };
  }
  const types = (values.type || values.t || "tcp").split(",");
  const servers = server.split(",");
  const candidates: ImportCandidate[] = servers.map((item, index) => {
    const p = {
      ...defaults,
      name: item.split("@")[0].replace(/:[0-9]+$/, "") || "NPS 连接",
      server: item.trim(),
      vkey: vkey.split(",")[index] || vkey.split(",")[0],
      connType: (types[index] || types[0] || "tcp").trim(),
      createdAt: 0,
      updatedAt: 0,
      autoStart: false,
    };
    return { profile: p, selected: true, note: "解析自启动命令" };
  });
  return {
    candidates,
    warnings: servers.length > 1 ? ["检测到多个服务端，将拆分为独立档案"] : [],
    errors: [],
  };
}

export const mockBackend: Backend = {
  async getBootstrap() {
    return bootstrap();
  },
  async saveProfile(p) {
    const copy = clone(p);
    const index = profiles.findIndex((item) => item.id === copy.id);
    const nowMs = Date.now();
    if (index >= 0) {
      copy.updatedAt = nowMs;
      profiles[index] = copy;
    } else {
      copy.id = id("profile");
      copy.createdAt = nowMs;
      copy.updatedAt = nowMs;
      profiles.push(copy);
      runtimes[copy.id] = {
        profileId: copy.id,
        state: "stopped",
        reconnects: 0,
        pendingRestart: false,
      };
    }
    mockEmit("profiles:changed", null);
    return {
      profile: clone(copy),
      pendingRestart: false,
      result: ok(),
    } as ProfileSaveResult;
  },
  async deleteProfile(profileId) {
    const idx = profiles.findIndex((item) => item.id === profileId);
    if (idx >= 0) profiles.splice(idx, 1);
    delete runtimes[profileId];
    delete logs[profileId];
    mockEmit("profiles:changed", null);
    return ok();
  },
  async duplicateProfile(profileId) {
    const p = profiles.find((item) => item.id === profileId);
    if (!p)
      return {
        profile: {} as Profile,
        pendingRestart: false,
        result: fail("档案不存在"),
      };
    const copy = clone(p);
    copy.id = "";
    copy.name = p.name + " 副本";
    return this.saveProfile(copy);
  },
  async importCommand(raw) {
    return parseImport(raw);
  },
  async commitImport(items) {
    const saved: Profile[] = [];
    for (const item of items) {
      const copy = clone(item);
      copy.id = id("profile");
      copy.createdAt = Date.now();
      copy.updatedAt = Date.now();
      profiles.push(copy);
      runtimes[copy.id] = {
        profileId: copy.id,
        state: "stopped",
        reconnects: 0,
        pendingRestart: false,
      };
      saved.push(copy);
    }
    mockEmit("profiles:changed", null);
    return { profiles: clone(saved), result: ok() } as ProfilesSaveResult;
  },
  async importProfiles() {
    return {
      profiles: [],
      result: fail("Mock 模式不读取本机文件"),
    } as ProfilesSaveResult;
  },
  async exportProfiles() {
    return {
      value: "/Users/demo/Downloads/npc-gui-profiles.json",
      result: ok(),
    } as StringResult;
  },
  async startProfile(profileId) {
    return startProfile(profileId);
  },
  async stopProfile(profileId) {
    return stopProfile(profileId);
  },
  async restartProfile(profileId) {
    await stopProfile(profileId);
    return startProfile(profileId);
  },
  async startAll() {
    const out: OperationResult[] = [];
    for (const p of profiles) {
      if (runtimes[p.id]?.state === "stopped" || !runtimes[p.id])
        out.push(await startProfile(p.id));
    }
    return out;
  },
  async stopAll() {
    const out: OperationResult[] = [];
    for (const p of profiles) out.push(await stopProfile(p.id));
    return out;
  },
  async getLogs(profileId, afterSeq, limit) {
    const list = (logs[profileId] ?? []).filter(
      (entry) => entry.seq > afterSeq,
    );
    const sliced = list.slice(-limit);
    return {
      profileId,
      entries: clone(sliced),
      lastSeq: list.length ? list[list.length - 1].seq : 0,
      truncated: list.length > limit,
    };
  },
  async getAllRecentLogs(limit) {
    const all = Object.values(logs)
      .flat()
      .sort((a, b) => a.time - b.time);
    return clone(all.slice(-limit));
  },
  async clearLogs(profileId) {
    logs[profileId] = [];
    seq[profileId] = 0;
    return ok();
  },
  async exportLogs() {
    return {
      value: "/Users/demo/Downloads/npc-log.log",
      result: ok(),
    } as StringResult;
  },
  async previewConfig(profileId, reveal) {
    const p = profiles.find((item) => item.id === profileId);
    return {
      path:
        "/Users/demo/Library/Application Support/npc-gui/profiles/" +
        profileId +
        "/npc.conf",
      content: p ? mockConfig(p, reveal) : "",
      command: "npc -config=npc.conf -log=stdout -debug=false",
    } as ConfigPreview;
  },
  async exportConfig() {
    return {
      value: "/Users/demo/Downloads/npc.conf",
      result: ok(),
    } as StringResult;
  },
  async getSettings() {
    return clone(settings);
  },
  async saveSettings(next) {
    Object.assign(settings, next);
    return { settings: clone(settings), result: ok() } as SettingsSaveResult;
  },
  async detectNpcBinaries() {
    return [clone(binary)];
  },
  async validateNpcBinary() {
    return { binary, candidates: [binary], result: ok() } as BinaryResult;
  },
  async setNpcBinary(pathValue) {
    binary = { ...binary, path: pathValue, source: "自定义", managed: false };
    return { binary, candidates: [binary], result: ok() } as BinaryResult;
  },
  async pickNpcBinary() {
    return { binary, candidates: [binary], result: ok() } as BinaryResult;
  },
  async downloadNpc() {
    for (let i = 0; i <= 20; i++) {
      await sleep(90);
      mockEmit("binary:progress", {
        stage: "下载 npc",
        received: i * 400000,
        total: 8000000,
        percent: i * 5,
      });
    }
    binary = { ...binary, managed: true, source: "GUI 下载" };
    const result = {
      binary,
      candidates: [binary],
      result: ok(),
    } as BinaryResult;
    mockEmit("binary:info", result);
    return result;
  },
  async cancelNpcDownload() {
    return ok();
  },
  async checkAppUpdate() {
    updateState = { ...updateState, state: "checking", error: "" };
    mockEmit("update:state", clone(updateState));
    await sleep(650);
    updateState = {
      ...updateState,
      state: "available",
      currentVersion: appInfo.version,
      latest: updateInfo,
      checkedAt: Date.now(),
    };
    mockEmit("update:state", clone(updateState));
    return { state: clone(updateState), result: ok() } as UpdateStateResult;
  },
  async downloadAppUpdate() {
    if (mockActiveDownloadId !== 0) {
      return {
        state: clone(updateState),
        result: fail("更新任务正在处理中，请稍候"),
      } as UpdateStateResult;
    }
    const runId = ++mockUpdateSeq;
    mockActiveDownloadId = runId;
    const isCanceled = () =>
      mockCanceledRunId === runId || mockActiveDownloadId !== runId;
    const finishCanceled = (): UpdateStateResult => {
      if (mockActiveDownloadId === runId) {
        mockActiveDownloadId = 0;
      }
      updateState = {
        ...updateState,
        seq: ++mockUpdateSeq,
        state: "available",
        canceling: false,
        progress: null,
        error: "",
        canDownload: true,
      };
      mockEmit("update:state", clone(updateState));
      return {
        state: clone(updateState),
        result: fail("已取消下载", "canceled"),
      } as UpdateStateResult;
    };

    const total = updateInfo.assetSize ?? 18_700_000;
    const stepMs = 70;
    const steps = 40;
    updateState = {
      ...updateState,
      seq: ++mockUpdateSeq,
      state: "downloading",
      canceling: false,
      error: "",
      progress: {
        seq: mockUpdateSeq,
        stage: "准备下载",
        received: 0,
        total,
        percent: 0,
        bytesPerSec: 0,
      },
    };
    mockEmit("update:state", clone(updateState));
    await sleep(220);
    if (isCanceled()) return finishCanceled();

    let prevReceived = 0;
    let lastTick = Date.now();
    for (let i = 1; i <= steps; i++) {
      await sleep(stepMs);
      if (isCanceled()) return finishCanceled();
      const nowTick = Date.now();
      const received = Math.round((total * i) / steps);
      const dt = Math.max(0.02, (nowTick - lastTick) / 1000);
      const speed = Math.round((received - prevReceived) / dt);
      prevReceived = received;
      lastTick = nowTick;
      const progress = {
        seq: ++mockUpdateSeq,
        stage: "下载更新",
        received,
        total,
        percent: (i / steps) * 100,
        bytesPerSec: speed,
      };
      updateState = { ...updateState, seq: progress.seq, progress };
      mockEmit("update:progress", progress);
    }

    if (isCanceled()) return finishCanceled();
    const verifyProgress = {
      seq: ++mockUpdateSeq,
      stage: "校验 SHA-256",
      received: 0,
      total: 0,
      percent: 0,
      bytesPerSec: 0,
    };
    updateState = { ...updateState, seq: verifyProgress.seq, progress: verifyProgress };
    mockEmit("update:progress", verifyProgress);
    await sleep(320);
    if (isCanceled()) return finishCanceled();

    const extractProgress = {
      seq: ++mockUpdateSeq,
      stage: "解压应用",
      received: 0,
      total: 0,
      percent: 0,
      bytesPerSec: 0,
    };
    updateState = { ...updateState, seq: extractProgress.seq, progress: extractProgress };
    mockEmit("update:progress", extractProgress);
    await sleep(360);
    if (isCanceled()) return finishCanceled();

    mockActiveDownloadId = 0;
    updateState = {
      ...updateState,
      seq: ++mockUpdateSeq,
      state: "ready",
      canceling: false,
      progress: null,
      error: "",
      stagedVersion: updateInfo.version,
      canDownload: true,
    };
    mockEmit("update:state", clone(updateState));
    return { state: clone(updateState), result: ok() } as UpdateStateResult;
  },
  async cancelAppUpdate() {
    if (mockActiveDownloadId === 0 || updateState.state !== "downloading") {
      return ok();
    }
    mockCanceledRunId = mockActiveDownloadId;
    const progress = {
      seq: ++mockUpdateSeq,
      stage: "正在取消",
      received: 0,
      total: 0,
      percent: 0,
      bytesPerSec: 0,
    };
    updateState = {
      ...updateState,
      seq: progress.seq,
      canceling: true,
      progress,
    };
    mockEmit("update:state", clone(updateState));
    return ok();
  },
  async discardAppUpdate() {
    updateState = {
      ...updateState,
      state: "available",
      progress: null,
      stagedVersion: "",
    };
    mockEmit("update:state", clone(updateState));
    return ok();
  },
  async applyAppUpdate() {
    updateState = { ...updateState, state: "applying" };
    mockEmit("update:state", clone(updateState));
    return {
      ok: true,
      message: "Mock 模式下不会真正重启",
    } as UpdateActionResult;
  },
  async getUpdateState() {
    return clone(updateState);
  },
  async openUpdateLog() {
    return ok();
  },
  async openDataDir() {
    return ok();
  },
  async openExternal() {
    return ok();
  },
  async openReleasePage() {
    return ok();
  },
  async openNpcReleasePage() {
    return ok();
  },
  async getDiagnostics() {
    return "NPC GUI 0.1.0 (mock)\nprofiles: 3\nnpc: 0.34.10";
  },
  async confirmQuit() {
    return;
  },
};
