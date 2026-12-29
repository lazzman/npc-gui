<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from "vue";
import { useCommandPreview } from "@/composables/useCommandPreview";
import { useRoute, useRouter } from "vue-router";
import {
  ArrowRight,
  Check,
  CircleAlert,
  Download,
  Eye,
  EyeOff,
  FileSearch,
  FolderOpen,
  KeyRound,
  Radio,
  ScanLine,
  ShieldCheck,
  TerminalSquare,
  Wifi,
  X,
} from "lucide-vue-next";
import type { BinaryInfo, Profile } from "@/lib/types";
import { emptyProfile } from "@/lib/types";
import { backend, errorMessage } from "@/lib/backend";
import { activeState } from "@/lib/format";
import { showAdmitKey, showSubprotocol } from "@/lib/command-import";
import { useAppStore } from "@/stores/app";
import { useProfilesStore } from "@/stores/profiles";
import { useRuntimesStore } from "@/stores/runtimes";
import BrandMark from "@/components/layout/BrandMark.vue";
import FormField from "@/components/ui/FormField.vue";
import ProgressBar from "@/components/ui/ProgressBar.vue";
import ImportReview from "@/components/profiles/ImportReview.vue";

const emit = defineEmits<{ "skip-setup": [] }>();

const app = useAppStore();
const profiles = useProfilesStore();
const runtimes = useRuntimesStore();
const route = useRoute();
const router = useRouter();

const step = ref(1);
const mode = ref<"manual" | "command">("command");
const draft = ref<Profile>(emptyProfile());
const revealVkey = ref(false);
const revealAdmit = ref(false);
const modKey = computed(() =>
  app.appInfo?.os === "darwin" ||
  (typeof navigator !== "undefined" && /Mac/i.test(navigator.platform))
    ? "⌘"
    : "Ctrl+",
);
const candidates = ref<BinaryInfo[]>([]);
const saving = ref(false);
const busy = computed(() => saving.value || profiles.importCommitInFlight);
const {
  raw: command,
  preview,
  parsing,
  showSource,
  sourceInput,
  sourceToggle,
  focusSource,
  toggleSource,
  chosen,
  canParse,
  canCommit,
  parse: parseCommand,
} = useCommandPreview(() => busy.value);
const createdId = ref("");
const startNow = ref(true);
const switchingBinary = ref(false);
const isRerun = computed(() => route.query.rerun === "1");
const errors = ref<Record<string, string>>({});
const binaryReady = computed(() => Boolean(app.binary?.path));
const existingProfiles = computed(() => profiles.items.length);
const createdProfile = computed(
  () =>
    profiles.items.find((p) => p.id === createdId.value) ||
    profiles.items[0] ||
    null,
);
const createdAlreadyActive = computed(() =>
  Boolean(
    createdProfile.value &&
      activeState(runtimes.get(createdProfile.value.id).state),
  ),
);
const progress = computed(() => app.binaryProgress);

async function openCommand(): Promise<void> {
  mode.value = "command";
  await nextTick();
  focusSource();
}

const stepLabel = computed(() => {
  if (step.value === 1) return "准备 npc";
  if (step.value === 2) return "添加连接";
  return "完成";
});

onMounted(() => {
  if (app.binary?.path && existingProfiles.value > 0 && !isRerun.value) {
    void router.replace("/");
    return;
  }
  if (isRerun.value) {
    step.value = 1;
    createdId.value = profiles.items[0]?.id || "";
  } else if (app.binary?.path) {
    step.value = existingProfiles.value ? 3 : 2;
    createdId.value = profiles.items[0]?.id || "";
  }
});

async function detect(): Promise<void> {
  candidates.value = await app.detectNpcBinaries();
  if (!candidates.value.length)
    app.toast("warn", "没有自动找到 npc", "请手动选择文件或下载最新版");
}

async function pick(): Promise<void> {
  const ok = await app.pickNpcBinary();
  if (ok && binaryReady.value) {
    switchingBinary.value = false;
    step.value = existingProfiles.value && !isRerun.value ? 3 : 2;
  }
}

async function download(): Promise<void> {
  const ok = await app.downloadNpc();
  if (ok) {
    switchingBinary.value = false;
    step.value = existingProfiles.value && !isRerun.value ? 3 : 2;
    app.toast("success", "npc 已就绪", app.binary?.version);
  }
}

async function selectCandidate(item: BinaryInfo): Promise<void> {
  const ok = await app.setNpcBinary(item.path);
  if (ok) {
    switchingBinary.value = false;
    step.value = existingProfiles.value && !isRerun.value ? 3 : 2;
  }
}

function nextFromBinary(): void {
  if (!binaryReady.value) {
    app.toast("warn", "请先准备 npc");
    return;
  }
  step.value = existingProfiles.value && !isRerun.value ? 3 : 2;
  createdId.value = profiles.items[0]?.id || createdId.value;
}

async function saveManual(): Promise<void> {
  errors.value = {};
  if (!draft.value.name.trim()) errors.value.name = "请填写名称";
  if (!draft.value.server.trim()) errors.value.server = "请填写服务端地址";
  else if (draft.value.server.includes(","))
    errors.value.server = "一个档案只能填写一个服务端";
  if (!draft.value.vkey.trim()) errors.value.vkey = "请填写 vkey";
  if (Object.keys(errors.value).length) {
    await nextTick();
    document
      .querySelector<HTMLElement>('.manual-panel [aria-invalid="true"]')
      ?.focus();
    return;
  }
  if (!binaryReady.value) {
    app.toast("warn", "请先准备 npc 二进制");
    step.value = 1;
    return;
  }
  saving.value = true;
  try {
    const result = await profiles.save(draft.value);
    if (result.result.ok) {
      createdId.value = result.profile.id;
      step.value = 3;
    } else {
      errors.value = result.result.fieldErrors ?? {};
      app.toast("error", "保存连接失败", result.result.message);
    }
  } catch (err) {
    app.toast("error", "保存连接失败", errorMessage(err));
  } finally {
    saving.value = false;
  }
}

async function importCommand(): Promise<void> {
  if (!canCommit.value) return;
  if (!binaryReady.value) {
    app.toast("warn", "请先准备 npc 二进制");
    step.value = 1;
    return;
  }
  saving.value = true;
  try {
    const result = await profiles.commitImport(
      chosen.value.map((candidate) => candidate.profile),
    );
    if (result.result.ok) {
      command.value = "";
      createdId.value = result.profiles[0]?.id || "";
      profiles.select(createdId.value);
      step.value = 3;
    } else {
      app.toast("error", "导入失败", result.result.message);
    }
  } catch (err) {
    app.toast("error", "导入失败", errorMessage(err));
  } finally {
    saving.value = false;
  }
}

async function finish(): Promise<void> {
  app.setupSkipped = true;
  if (startNow.value && createdProfile.value && !createdAlreadyActive.value) {
    try {
      const result = await backend.startProfile(createdProfile.value.id);
      if (!result.ok) app.toast("warn", "连接未能启动", result.message);
    } catch (err) {
      app.toast("warn", "连接未能启动", errorMessage(err));
    }
  }
  await router.push("/");
}

async function changeTheme(event: Event): Promise<void> {
  const control = event.target as HTMLSelectElement;
  const result = await app.patchSettings({ theme: control.value });
  if (!result.ok) {
    control.value = app.settings.theme;
    app.toast("error", "外观保存失败", result.message);
  }
}

function skip(): void {
  app.setupSkipped = true;
  emit("skip-setup");
  void router.push("/");
}
</script>

<template>
  <div class="setup">
    <section class="setup-visual">
      <div class="visual-top">
        <BrandMark :size="42" />
        <span class="visual-brand">NPC GUI</span>
        <label class="setup-theme" for="setup-theme"
          ><span>外观</span
          ><select
            id="setup-theme"
            class="select"
            :value="app.theme"
            :disabled="app.settingsSaving"
            @change="changeTheme"
          >
            <option value="system">跟随系统</option>
            <option value="light">明色</option>
            <option value="dark">暗色</option>
          </select></label
        >
      </div>

      <div class="visual-copy">
        <h1>把内网服务<br /><span>带到公网。</span></h1>

        <div class="visual-points">
          <div class="visual-point">
            <span class="point-icon"><Radio :size="16" /></span>
            <div>
              <strong>多连接并行</strong
              ><small>每个档案一个独立 npc 进程</small>
            </div>
          </div>
          <div class="visual-point">
            <span class="point-icon"><TerminalSquare :size="16" /></span>
            <div>
              <strong>日志实时可见</strong
              ><small>桥接、重连与错误不再藏在终端里</small>
            </div>
          </div>
          <div class="visual-point">
            <span class="point-icon"><ShieldCheck :size="16" /></span>
            <div>
              <strong>密钥不进命令行</strong
              ><small>通过本地配置文件启动，密钥不暴露在进程参数中</small>
            </div>
          </div>
        </div>
      </div>

      <div class="visual-foot mono">
        <span>NPC GUI</span>
        <span>v{{ app.version }}</span>
      </div>
    </section>

    <main class="setup-panel">
      <div class="setup-card">
        <div class="setup-top-row">
          <div class="stepper">
            <div
              v-for="n in 3"
              :key="n"
              class="step"
              :aria-current="step === n ? 'step' : undefined"
              :class="{ active: step === n, done: step > n }"
            >
              <button
                v-if="step > n"
                class="step-jump"
                type="button"
                :disabled="busy"
                @click="step = n"
              >
                <span class="step-dot"><Check :size="11" /></span>
                <span class="step-text">
                  {{ n === 1 ? "准备 npc" : n === 2 ? "添加连接" : "完成" }}
                </span>
              </button>
              <template v-else>
                <span class="step-dot">
                  <span>{{ n }}</span>
                </span>
                <span class="step-text">
                  {{ n === 1 ? "准备 npc" : n === 2 ? "添加连接" : "完成" }}
                </span>
              </template>
              <span v-if="n < 3" class="step-line" />
            </div>
          </div>
          <button
            v-if="step < 3"
            class="skip-link"
            type="button"
            :disabled="busy"
            @click="skip"
          >
            跳过引导
          </button>
        </div>

        <div v-if="step === 1" class="step-panel">
          <div class="step-head">
            <h2>先准备 npc</h2>
            <p>
              客户端负责管理进程，但实际的穿透协议由官方 npc
              执行。可以自动下载，或使用本机已有文件。
            </p>
          </div>

          <div v-if="binaryReady" class="binary-ready">
            <span class="ready-icon"><Check :size="18" /></span>
            <div class="ready-copy">
              <strong>npc {{ app.binary?.version }} 已就绪</strong>
              <span class="mono ellipsis">{{ app.binary?.path }}</span>
            </div>
            <button
              class="btn btn-ghost btn-sm"
              type="button"
              @click="switchingBinary = !switchingBinary"
            >
              {{ switchingBinary ? "收起" : "更换 npc" }}
            </button>
            <button
              class="btn btn-primary btn-sm"
              type="button"
              @click="nextFromBinary"
            >
              下一步 <ArrowRight :size="13" />
            </button>
          </div>

          <template v-if="!binaryReady || switchingBinary">
            <div class="binary-options">
              <button
                class="binary-option primary"
                type="button"
                :disabled="app.binaryDownloading"
                @click="download"
              >
                <span class="option-icon"><Download :size="18" /></span>
                <span class="option-copy">
                  <strong>下载最新 npc</strong>
                  <small>来自上游 GitHub Releases，自动校验 SHA-256</small>
                </span>
                <span v-if="app.binaryDownloading" class="spinner" />
                <ArrowRight v-else :size="16" />
              </button>
              <button
                class="binary-option"
                type="button"
                :disabled="app.binaryDownloading"
                @click="pick"
              >
                <span class="option-icon"><FolderOpen :size="18" /></span>
                <span class="option-copy">
                  <strong>选择本地文件</strong>
                  <small>已经在使用 npc？直接指向它</small>
                </span>
                <ArrowRight :size="16" />
              </button>
              <button
                class="binary-option"
                type="button"
                :disabled="app.binaryDownloading"
                @click="detect"
              >
                <span class="option-icon"><FileSearch :size="18" /></span>
                <span class="option-copy">
                  <strong>自动检测</strong>
                  <small>检查 PATH 和常见安装位置</small>
                </span>
                <ArrowRight :size="16" />
              </button>
            </div>

            <div v-if="app.binaryDownloading" class="download-box">
              <div class="download-row">
                <span>{{ progress?.stage || "下载 npc" }}</span>
                <span class="mono"
                  >{{ progress?.percent?.toFixed(0) || 0 }}%</span
                >
              </div>
              <ProgressBar :value="progress?.percent || 0" />
              <div class="download-foot">
                <button
                  class="btn btn-ghost btn-sm"
                  type="button"
                  @click="app.cancelNpcDownload"
                >
                  <X :size="12" /> 取消下载
                </button>
              </div>
            </div>

            <div v-if="candidates.length" class="detected">
              <span class="label">发现的 npc 文件</span>
              <button
                v-for="item in candidates"
                :key="item.path"
                class="detected-item"
                type="button"
                @click="selectCandidate(item)"
              >
                <span class="dot dot-online" />
                <span class="mono ellipsis">{{ item.path }}</span>
                <span class="badge">v{{ item.version }}</span>
              </button>
            </div>
          </template>

          <div class="step-tip">
            <ShieldCheck :size="14" />
            <span
              >npc 以独立子进程运行；更新客户端不会替换你正在使用的 npc
              版本。</span
            >
          </div>
        </div>

        <div v-else-if="step === 2" class="step-panel">
          <div class="step-head">
            <h2>添加第一个连接</h2>
            <p>
              从 NPS 管理台的客户端页面复制启动命令，或手动填写服务端地址、vkey
              和连接方式。
            </p>
          </div>

          <div class="mode-tabs">
            <button
              class="mode-tab"
              :class="{ active: mode === 'command' }"
              :aria-pressed="mode === 'command'"
              :disabled="busy"
              type="button"
              @click="openCommand"
            >
              <ScanLine :size="14" /> 粘贴命令
            </button>
            <button
              class="mode-tab"
              :class="{ active: mode === 'manual' }"
              :aria-pressed="mode === 'manual'"
              :disabled="busy"
              type="button"
              @click="mode = 'manual'"
            >
              <Wifi :size="14" /> 手动填写
            </button>
          </div>

          <div v-if="mode === 'manual'" class="manual-panel">
            <div class="form-grid">
              <FormField
                label="档案名称"
                :error="errors.name"
                html-for="setup-name"
              >
                <input
                  id="setup-name"
                  v-model="draft.name"
                  class="input"
                  :aria-invalid="errors.name ? 'true' : 'false'"
                  :aria-describedby="errors.name ? 'setup-name-error' : undefined"
                  placeholder="例如：公司跳板"
                  maxlength="64"
                />
              </FormField>
              <FormField
                label="连接方式"
                :error="errors.connType"
                html-for="setup-type"
              >
                <select
                  id="setup-type"
                  v-model="draft.connType"
                  class="select"
                  :aria-invalid="errors.connType ? 'true' : 'false'"
                  :aria-describedby="errors.connType ? 'setup-type-error' : undefined"
                >
                  <option value="auto">自动协商（auto）</option>
                  <option value="tcp">TCP</option>
                  <option value="tls">TLS</option>
                  <option value="kcp">KCP</option>
                  <option value="quic">QUIC</option>
                  <option value="ws">WebSocket</option>
                  <option value="wss">WebSocket + TLS</option>
                  <option value="http">HTTP</option>
                  <option value="https">HTTPS</option>
                </select>
              </FormField>
              <FormField
                class="span-2"
                label="服务端地址"
                :error="errors.server"
                html-for="setup-server"
              >
                <input
                  id="setup-server"
                  v-model="draft.server"
                  class="input mono"
                  :aria-invalid="errors.server ? 'true' : 'false'"
                  :aria-describedby="errors.server ? 'setup-server-error' : undefined"
                  placeholder="nps.example.com:8024"
                  spellcheck="false"
                />
              </FormField>
              <FormField
                class="span-2"
                label="vkey"
                :error="errors.vkey"
                html-for="setup-vkey"
                hint="从 NPS 客户端页面复制，保存在本地配置文件中。"
              >
                <div class="input-affix">
                  <KeyRound class="field-icon" :size="15" />
                  <input
                    id="setup-vkey"
                    v-model="draft.vkey"
                    class="input mono"
                    :type="revealVkey ? 'text' : 'password'"
                    :aria-invalid="errors.vkey ? 'true' : 'false'"
                    :aria-describedby="errors.vkey ? 'setup-vkey-error' : 'setup-vkey-hint'"
                    placeholder="客户端密钥"
                    spellcheck="false"
                    autocomplete="off"
                  />
                  <button
                    class="affix btn btn-ghost btn-sm btn-icon"
                    type="button"
                    :aria-label="revealVkey ? '隐藏 vkey' : '显示 vkey'"
                    @click="revealVkey = !revealVkey"
                  >
                    <EyeOff v-if="revealVkey" :size="15" />
                    <Eye v-else :size="15" />
                  </button>
                </div>
              </FormField>
              <FormField
                v-if="showSubprotocol(draft)"
                class="span-2"
                label="WebSocket 子协议"
                optional
                html-for="setup-subprotocol"
              >
                <input
                  id="setup-subprotocol"
                  v-model="draft.subprotocol"
                  class="input mono"
                  placeholder="binary"
                  spellcheck="false"
                />
              </FormField>
              <FormField
                v-if="showAdmitKey(draft)"
                class="span-2"
                label="准入密钥"
                optional
                html-for="setup-admit-key"
                hint="保存在本机配置中，配置预览默认隐藏。"
              >
                <div class="input-affix">
                  <input
                    id="setup-admit-key"
                    v-model="draft.admitKey"
                    class="input mono"
                    :type="revealAdmit ? 'text' : 'password'"
                    placeholder="可选，从 launch 链接或服务端获取"
                    aria-describedby="setup-admit-key-hint"
                    autocomplete="new-password"
                    spellcheck="false"
                  />
                  <button
                    class="affix btn btn-ghost btn-sm btn-icon"
                    type="button"
                    :aria-label="revealAdmit ? '隐藏准入密钥' : '显示准入密钥'"
                    @click="revealAdmit = !revealAdmit"
                  >
                    <EyeOff v-if="revealAdmit" :size="15" />
                    <Eye v-else :size="15" />
                  </button>
                </div>
              </FormField>
            </div>
          </div>

          <div v-else class="command-panel">
            <button
              v-if="preview?.candidates.length"
              ref="sourceToggle"
              class="btn btn-secondary btn-sm source-toggle"
              type="button"
              :disabled="busy"
              :aria-expanded="showSource"
              @click="toggleSource"
            >
              {{ showSource ? "收起原命令" : "编辑原命令（含密钥）" }}
            </button>
            <template v-if="showSource">
              <label class="label" for="setup-command">NPS 启动命令</label>
              <textarea
                id="setup-command"
                ref="sourceInput"
                v-model="command"
                autocomplete="off"
                :aria-invalid="Boolean(preview?.errors.length)"
                @keydown.ctrl.enter.prevent="parseCommand"
                @keydown.meta.enter.prevent="parseCommand"
                :disabled="busy"
                class="textarea mono"
                rows="4"
                spellcheck="false"
                placeholder='例如：./npc -launch="npc://vkey@nps.example.test:8024/ws?type=auto&subprotocol=binary&admit_key=…"'
              />
              <span class="command-safety">
                <ShieldCheck :size="14" /> 只解析配置，不执行命令（按 {{ modKey }}Enter 快速解析）
              </span>
              <div v-if="preview?.candidates.length" class="reparse-row">
                <button
                  class="btn btn-secondary btn-sm"
                  type="button"
                  :disabled="!canParse"
                  @click="parseCommand"
                >
                  <span v-if="parsing" class="spinner" />
                  <ScanLine v-else :size="14" />
                  {{ parsing ? "正在解析…" : "重新解析" }}
                </button>
              </div>
              <details class="supported-formats">
                <summary>支持哪些命令？</summary>
                <p>
                  支持 Windows / macOS / Linux 的 npc 启动命令、Docker 包装命令、旧版
                  -server / -vkey 参数及新版 -launch npc:// 链接。多服务端旧命令会拆成独立档案；不会运行
                  Docker，也不会读取远程配置。
                </p>
              </details>
            </template>
            <span v-if="preview?.candidates.length" class="hint"
              >{{ chosen.length }} 个待导入连接</span
            >
            <div v-if="preview?.errors?.length" class="error-box" role="alert">
              <CircleAlert :size="14" />
              <span>{{ preview.errors[0] }}</span>
            </div>
            <div v-if="preview?.warnings?.length" class="warn-box">
              <span>{{ preview.warnings[0] }}</span>
            </div>
            <ImportReview
              v-if="preview?.candidates?.length"
              v-model="preview.candidates"
              :disabled="busy"
            />
          </div>

          <div class="step-actions">
            <button
              class="btn btn-ghost"
              type="button"
              :disabled="busy"
              @click="step = 1"
            >
              <ArrowRight :size="13" class="back-icon" /> 上一步
            </button>
            <button
              v-if="mode === 'manual'"
              class="btn btn-primary"
              type="button"
              :disabled="saving"
              @click="saveManual"
            >
              <span v-if="saving" class="spinner" />
              {{ saving ? "正在保存…" : "保存并继续" }}
              <ArrowRight v-if="!saving" :size="14" />
            </button>
            <button
              v-else-if="!preview?.candidates.length"
              class="btn btn-primary"
              type="button"
              :disabled="!canParse"
              @click="parseCommand"
            >
              <span v-if="parsing" class="spinner" />
              <ScanLine v-else :size="14" />
              {{ parsing ? "正在解析…" : "解析命令" }}
            </button>
            <button
              v-else
              class="btn btn-primary"
              type="button"
              :disabled="!canCommit"
              @click="importCommand"
            >
              <span v-if="saving" class="spinner" />
              {{ saving ? "正在导入…" : "导入 " + chosen.length + " 个连接" }}
              <ArrowRight v-if="!saving" :size="14" />
            </button>
          </div>
        </div>

        <div v-else class="step-panel finish-panel">
          <div class="finish-mark">
            <span class="finish-ring"><Check :size="26" /></span>
          </div>
          <div class="step-head centered">
            <h2>可以出发了</h2>
            <p>配置已保存。启动后可以随时在总览查看连接状态和日志。</p>
          </div>

          <div class="summary">
            <div class="summary-row">
              <span>npc 核心</span>
              <span class="mono">{{ app.binary?.version || "未配置" }}</span>
            </div>
            <div class="summary-row">
              <span>连接档案</span>
              <span class="mono">{{ createdProfile?.name || "—" }}</span>
            </div>
            <div class="summary-row">
              <span>服务端</span>
              <span class="mono">{{ createdProfile?.server || "—" }}</span>
            </div>
          </div>

          <div v-if="createdAlreadyActive" class="start-option is-running">
            <span class="start-copy">
              <strong>该连接已在运行中</strong>
              <small>进入总览后可直接查看实时状态和日志</small>
            </span>
            <span class="badge badge-ok">在线</span>
          </div>
          <label v-else class="start-option">
            <span class="start-copy">
              <strong>完成后立即启动</strong>
              <small>应用会打开总览并启动这个连接</small>
            </span>
            <input v-model="startNow" type="checkbox" class="native-check" />
          </label>

          <div class="step-actions">
            <button class="btn btn-ghost" type="button" @click="step = 2">
              返回修改
            </button>
            <button
              class="btn btn-primary btn-lg"
              type="button"
              @click="finish"
            >
              完成并进入总览 <ArrowRight :size="15" />
            </button>
          </div>
        </div>

        <div class="setup-foot">
          <span>步骤 {{ step }} / 3 · {{ stepLabel }}</span>
        </div>
      </div>
    </main>
  </div>
</template>

<style scoped>
.setup {
  height: 100vh;
  display: grid;
  grid-auto-rows: minmax(min-content, auto);
  grid-template-columns: minmax(380px, 1.02fr) minmax(520px, 0.98fr);
  background: var(--bg);
  overflow: auto;
}

.setup-visual {
  position: relative;
  display: flex;
  flex-direction: column;
  padding: 46px 52px 34px;
  overflow: hidden;
  border-right: 2px solid var(--obi-border);
  background: var(--obi-bg);
  color: var(--obi-text);
}

.visual-grid {
  display: none;
}

.visual-top {
  position: relative;
  display: flex;
  align-items: center;
  gap: 11px;
}

.setup-theme {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-left: auto;
  color: var(--obi-text-muted);
  font-size: 12px;
  font-weight: 600;
}
.setup-theme .select {
  width: 128px;
  min-height: 34px;
  font-size: 12px;
  background-color: #171614;
  border-color: rgb(253 250 244 / 28%);
  color: #fdfaf4;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 12 12' fill='none'%3E%3Cpath d='M3 4.5L6 7.5L9 4.5' stroke='%23fdfaf4' stroke-width='1.6' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E");
}

.visual-brand {
  font-family: var(--font-display);
  font-size: 17px;
  font-weight: 800;
  letter-spacing: 0.04em;
}

.visual-copy {
  position: relative;
  margin-top: auto;
  margin-bottom: auto;
  max-width: 480px;
}

.visual-copy h1 {
  margin-top: 12px;
  font-family: var(--font-display);
  font-size: clamp(38px, 4.4vw, 60px);
  line-height: 1.04;
  letter-spacing: -0.03em;
  font-weight: 800;
  color: #fdfaf4;
}

.visual-copy h1 span {
  display: inline-block;
  margin-top: 6px;
  padding: 2px 10px 6px;
  background: #171614;
  color: #f0b132;
}

.visual-points {
  display: flex;
  flex-direction: column;
  gap: 14px;
  margin-top: 34px;
}

.visual-point {
  display: flex;
  align-items: center;
  gap: 12px;
}

.point-icon {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  flex: none;
  border: 1.5px solid #171614;
  border-radius: var(--radius-sm);
  background: #171614;
  color: #f0b132;
}

.visual-point div {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.visual-point strong {
  font-size: 13px;
  font-weight: 800;
  color: #fdfaf4;
}

.visual-point small {
  color: var(--obi-text-muted);
  font-size: 12px;
}

.visual-foot {
  position: relative;
  display: flex;
  justify-content: space-between;
  color: var(--obi-text-muted);
  font-size: 12px;
  font-weight: 600;
  padding-top: 16px;
  border-top: 1.5px solid rgb(23 22 20 / 35%);
}

.setup-panel {
  display: flex;
  min-width: 0;
  align-items: center;
  justify-content: center;
  padding: 42px 40px;
  background: var(--bg);
}

.setup-card {
  position: relative;
  width: min(520px, 100%);
}

.setup-top-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 28px;
}

.skip-link {
  flex: none;
  padding: 4px 8px;
  border: 0;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-3);
  font-size: 12px;
}

.skip-link:hover {
  background: var(--surface-2);
  color: var(--text);
}

.stepper {
  display: flex;
  align-items: center;
  gap: 0;
  min-width: 0;
}

.step-jump {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 0;
  border: 0;
  background: transparent;
  color: inherit;
}

.step-jump:hover {
  text-decoration: underline;
}

.step:not(:last-child) {
  flex: 0 1 auto;
  min-width: 0;
}

.step {
  display: flex;
  align-items: center;
  gap: 7px;
  color: var(--text-4);
  font-size: 12px;
  white-space: nowrap;
}

.step.active {
  color: var(--text);
}

.step.done {
  color: var(--accent);
}

.step-dot {
  display: grid;
  flex: none;
  place-items: center;
  width: 22px;
  height: 22px;
  border: 1.5px solid var(--control-border);
  border-radius: 50%;
  background: var(--surface-2);
  font-size: 12px;
  font-family: var(--font-mono);
}

.step.active .step-dot {
  border-color: var(--accent);
  color: var(--accent);
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.step.done .step-dot {
  border-color: var(--accent-border);
  background: var(--accent-soft);
}

.step-line {
  min-width: 0;
  width: 38px;
  height: 1.5px;
  margin: 0 9px;
  background: var(--control-border);
}

.step-panel {
  animation: step-in 260ms var(--ease);
}

.step-head {
  margin-bottom: 22px;
}

.step-head.centered {
  text-align: center;
}

.step-head h2 {
  margin-top: 7px;
  font-size: 25px;
  letter-spacing: -0.035em;
}

.step-head p {
  margin-top: 7px;
  color: var(--text-2);
  font-size: 13.5px;
  line-height: 1.65;
}

.binary-ready {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  padding: 12px;
  border: 1px solid var(--ok);
  border-radius: var(--radius-md);
  background: var(--ok-soft);
}

.ready-icon {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  flex: none;
  border-radius: 50%;
  background: var(--ok-soft);
  color: var(--ok);
}

.ready-copy {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.ready-copy strong {
  font-size: 12px;
}

.ready-copy .mono {
  color: var(--text-3);
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.binary-options {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 10px;
}

.binary-option {
  display: flex;
  align-items: center;
  gap: 11px;
  width: 100%;
  padding: 13px;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--surface);
  color: var(--text);
  text-align: left;
  transition:
    border-color var(--speed) var(--ease),
    background var(--speed) var(--ease);
}

.binary-option:hover:not(:disabled) {
  border-color: var(--border-strong);
  background: var(--surface-2);
}

.binary-option.primary {
  border-color: var(--accent-border);
  background: var(--accent-soft);
}

.option-icon {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  flex: none;
  border-radius: var(--radius-sm);
  border: 1.5px solid var(--border-strong);
  background: var(--bg-soft);
  color: var(--accent);
}

.option-copy {
  display: flex;
  flex-direction: column;
  gap: 2px;
  flex: 1;
  min-width: 0;
}

.option-copy strong {
  font-size: 13.5px;
  font-weight: 600;
}

.option-copy small {
  color: var(--text-3);
  font-size: 12px;
}

.download-box {
  margin-top: 12px;
  padding: 11px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg-soft);
}

.download-row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 7px;
  color: var(--text-2);
  font-size: 12px;
}

.download-foot {
  display: flex;
  justify-content: flex-end;
  margin-top: 8px;
}

.detected {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-top: 14px;
}

.detected-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg-soft);
  color: var(--text);
  text-align: left;
}

.detected-item .mono {
  flex: 1;
  min-width: 0;
  font-size: 12px;
}

.step-tip {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  margin-top: 17px;
  color: var(--text-3);
  font-size: 12px;
  line-height: 1.5;
}

.step-tip svg {
  flex: none;
  margin-top: 2px;
}

.reparse-row {
  display: flex;
  justify-content: flex-end;
}

.mode-tabs {
  display: flex;
  gap: 2px;
  padding: 2px;
  border: 1.5px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: var(--bg-soft);
  margin-bottom: 16px;
}

.mode-tab {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  flex: 1;
  min-height: 32px;
  border: 1px solid transparent;
  border-radius: 2px;
  background: transparent;
  color: var(--text-2);
  font-size: 12px;
  font-weight: 700;
}

.mode-tab.active {
  color: var(--ink-on);
  background: var(--ink);
  border-color: var(--ink);
}

.manual-panel {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.form-grid .span-2 {
  grid-column: span 2;
}

.field-icon {
  position: absolute;
  left: 11px;
  top: 50%;
  transform: translateY(-50%);
  color: var(--text-4);
}

.input-affix .field-icon + .input {
  padding-left: 33px;
}

.command-panel {
  display: flex;
  flex-direction: column;
  gap: 9px;
}

.command-panel .textarea {
  min-height: 108px;
}

.command-panel > .source-toggle {
  align-self: flex-start;
}

.command-safety {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--text-2);
  font-size: 12px;
}

.supported-formats {
  color: var(--text-3);
  font-size: 12px;
}

.supported-formats summary {
  cursor: pointer;
  width: fit-content;
}

.supported-formats p {
  padding-top: 6px;
  line-height: 1.65;
}

.error-box,
.warn-box {
  display: flex;
  overflow-wrap: anywhere;
  align-items: center;
  gap: 7px;
  padding: 8px 10px;
  border-radius: var(--radius-sm);
  font-size: 12px;
}

.error-box {
  color: var(--error);
  background: var(--error-soft);
}

.warn-box {
  color: var(--warn);
  background: var(--warn-soft);
}

.step-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
  margin-top: 24px;
}

.back-icon {
  transform: rotate(180deg);
}

.finish-panel {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.finish-mark {
  display: grid;
  place-items: center;
  margin: 3px 0 14px;
}

.finish-ring {
  display: grid;
  place-items: center;
  width: 62px;
  height: 62px;
  border: 1px solid var(--accent-border);
  border-radius: 50%;
  background: var(--accent-soft);
  color: var(--accent);
}

.summary {
  width: 100%;
  margin-top: 7px;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--bg-soft);
  overflow: hidden;
}

.summary-row {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  font-size: 12px;
  color: var(--text-3);
}

.summary-row + .summary-row {
  border-top: 1px solid var(--border-soft);
}

.summary-row .mono {
  color: var(--text-2);
  font-size: 12px;
  text-align: right;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.start-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  margin-top: 13px;
  padding: 11px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--surface);
}

.start-copy {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.start-copy strong {
  font-size: 13.5px;
}

.start-copy small {
  color: var(--text-3);
  font-size: 12px;
}

.native-check {
  width: 16px;
  height: 16px;
  accent-color: var(--accent);
}

.finish-panel .step-actions {
  width: 100%;
}

.setup-foot {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 30px;
  padding-top: 13px;
  border-top: 1px solid var(--border-soft);
  color: var(--text-4);
  font-size: 12px;
}

.text-link {
  border: 0;
  background: transparent;
  color: var(--text-3);
  font-size: 12px;
}

.text-link:hover {
  color: var(--text);
  text-decoration: underline;
}

@keyframes step-in {
  from {
    opacity: 0;
    transform: translateY(5px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (max-width: 1040px) {
  .setup {
    display: flex;
    flex-direction: column;
    height: 100vh;
    overflow-y: auto;
  }

  .setup-visual {
    flex: none;
    overflow: visible;
    padding: 20px 22px;
    border-right: 0;
    border-bottom: 1px solid var(--border-soft);
  }

  .visual-copy {
    margin: 14px 0 12px;
  }

  .visual-copy h1 {
    margin-top: 0;
    font-size: clamp(26px, 5vw, 34px);
    line-height: 1.14;
  }

  .visual-points,
  .visual-foot {
    display: none;
  }

  .setup-panel {
    flex: 1 0 auto;
    align-items: flex-start;
    padding: 28px 20px 32px;
  }
}

@media (max-width: 520px) {
  .setup-visual {
    padding: 16px;
  }

  .visual-copy h1 {
    font-size: 32px;
    margin-top: 0;
  }

  .visual-foot {
    padding-top: 10px;
  }

  .setup-theme .select {
    width: 106px;
  }

  .setup-panel {
    padding-inline: 16px;
  }

  .form-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .form-grid .span-2 {
    grid-column: auto;
  }

  .step-line {
    margin-inline: 4px;
  }

  .step-actions .btn {
    padding-inline: 9px;
    font-size: 13px;
  }
}
</style>
