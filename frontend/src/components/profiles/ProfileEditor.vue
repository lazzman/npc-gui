<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from "vue";
import {
  Copy,
  Download,
  Eye,
  EyeOff,
  FileCode2,
  Play,
  Plus,
  RotateCw,
  Save,
  Square,
  TerminalSquare,
  Trash2,
  TriangleAlert,
  WandSparkles,
} from "lucide-vue-next";
import type { ConfigPreview, Profile, RuntimeInfo } from "@/lib/types";
import { emptyProfile } from "@/lib/types";
import { hasActiveProcess, isTransitioning } from "@/lib/connection-filter";
import { backend, errorMessage } from "@/lib/backend";
import {
  applyCommandProfile as fillProfileFromCommand,
  showAdmitKey,
  showSubprotocol,
} from "@/lib/command-import";
import { useAppStore } from "@/stores/app";
import { useRuntimesStore } from "@/stores/runtimes";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import FormField from "@/components/ui/FormField.vue";
import ToggleSwitch from "@/components/ui/ToggleSwitch.vue";
import CodeBlock from "@/components/ui/CodeBlock.vue";
import CommandFill from "@/components/profiles/CommandFill.vue";

const app = useAppStore();
const runtimes = useRuntimesStore();

const props = defineProps<{
  profile: Profile;
  runtime: RuntimeInfo;
  fieldErrors: Record<string, string>;
  saving: boolean;
  pendingRestart: boolean;
}>();

const emit = defineEmits<{
  save: [Profile];
  start: [];
  stop: [];
  restart: [];
  logs: [];
  duplicate: [];
  delete: [];
  exportConfig: [];
  dirty: [boolean];
  clearErrors: [];
}>();

type Tab = "basic" | "network" | "advanced" | "extensions" | "preview";
const tab = ref<Tab>("basic");
const editorBody = ref<HTMLElement | null>(null);
const attempted = ref(false);
const touched = ref<Record<string, boolean>>({});
const selectedSnippet = ref("tcp");
const revealKey = ref(false);
const revealAdmitKey = ref(false);
const revealWebPass = ref(false);
const revealBasicPass = ref(false);
const modKey = computed(() =>
  app.appInfo?.os === "darwin" ||
  (typeof navigator !== "undefined" && /Mac/i.test(navigator.platform))
    ? "⌘"
    : "Ctrl+",
);
const draft = ref<Profile>(emptyProfile());
const snapshot = ref("");
const preview = ref<ConfigPreview | null>(null);
const previewLoading = ref(false);
const previewError = ref("");
const revealPreview = ref(false);
const previewRevision = ref(0);

const isNew = computed(() => !props.profile.id);
const active = computed(() => hasActiveProcess(props.runtime));
const actionBusy = computed(() => runtimes.isBusy(props.profile.id));
const processLocked = computed(
  () => actionBusy.value || isTransitioning(props.runtime.state),
);
const dirty = computed(() => JSON.stringify(draft.value) !== snapshot.value);
const statusError = computed(() => props.runtime.lastError || "");
const pendingPreviewRefresh = ref(false);

function reset(profile: Profile): void {
  attempted.value = false;
  touched.value = {};
  draft.value = JSON.parse(JSON.stringify(profile)) as Profile;
  snapshot.value = JSON.stringify(draft.value);
  revealKey.value = false;
  revealAdmitKey.value = false;
  revealWebPass.value = false;
  revealBasicPass.value = false;
  revealPreview.value = false;
  preview.value = null;
  previewError.value = "";
  tab.value = "basic";
}

watch(
  () => props.profile?.id,
  () => {
    if (props.profile) reset(props.profile);
  },
  { immediate: true },
);

watch(
  () => props.profile?.updatedAt,
  (value, old) => {
    if (value !== old && !dirty.value && props.profile) reset(props.profile);
  },
);

watch(dirty, (value) => emit("dirty", value), { immediate: true });

const localErrors = computed<Record<string, string>>(() => {
  const errors: Record<string, string> = {};
  if (!draft.value.name.trim()) errors.name = "请填写档案名称";
  if (!draft.value.server.trim()) errors.server = "请填写服务端地址";
  else if (draft.value.server.includes(","))
    errors.server = "一个档案只能填写一个服务端";
  if (!draft.value.vkey.trim()) errors.vkey = "请填写 vkey";
  if (!draft.value.connType) errors.connType = "请选择连接方式";
  return errors;
});

function touch(field: string): void {
  touched.value = { ...touched.value, [field]: true };
}

const errors = computed<Record<string, string>>(() => {
  const visibleLocal: Record<string, string> = {};
  for (const [key, message] of Object.entries(localErrors.value)) {
    if (attempted.value || touched.value[key]) visibleLocal[key] = message;
  }
  return {
    ...props.fieldErrors,
    ...visibleLocal,
  };
});

const errorSections: Partial<Record<Tab, string[]>> = {
  basic: [
    "name",
    "connType",
    "subprotocol",
    "admitKey",
    "server",
    "vkey",
    "logLevel",
  ],
  network: ["proxyUrl", "localIp", "ntpInterval", "disconnectTimeout"],
  advanced: ["__limits", "protoVersion"],
  extensions: ["extraCommon", "extraSections"],
};

function tabHasError(id: Tab): boolean {
  return Boolean(errorSections[id]?.some((field) => errors.value[field]));
}

async function focusInvalid(fields: Record<string, string>): Promise<void> {
  const section = sections.find(({ id }) =>
    errorSections[id]?.some((field) => fields[field]),
  );
  if (!section) return;
  tab.value = section.id;
  await nextTick();
  editorBody.value
    ?.querySelector<HTMLElement>(
      ".has-error :is(input, select, textarea), [aria-invalid=true]",
    )
    ?.focus();
}

watch(() => props.fieldErrors, focusInvalid);
watch(tab, () => {
  if (editorBody.value) editorBody.value.scrollTop = 0;
});

const protoAuto = computed({
  get: () =>
    draft.value.protoVersion === null || draft.value.protoVersion === undefined,
  set: (value: boolean) => {
    draft.value.protoVersion = value ? null : 0;
  },
});

const autoStartModel = computed({
  get: () => draft.value.autoStart ?? false,
  set: (value: boolean) => {
    draft.value.autoStart = value;
  },
});

const cryptModel = computed({
  get: () => draft.value.crypt ?? false,
  set: (value: boolean) => {
    draft.value.crypt = value;
  },
});

const compressModel = computed({
  get: () => draft.value.compress ?? false,
  set: (value: boolean) => {
    draft.value.compress = value;
  },
});

const skipVerifyModel = computed({
  get: () => draft.value.skipTlsVerify ?? false,
  set: (value: boolean) => {
    draft.value.skipTlsVerify = value;
  },
});

const disableP2pModel = computed({
  get: () => draft.value.disableP2p ?? false,
  set: (value: boolean) => {
    draft.value.disableP2p = value;
  },
});

const snippets: Record<string, { label: string; text: string }> = {
  tcp: {
    label: "TCP 隧道",
    text: "[tcp]\nmode=tcp\nserver_port=10000\ntarget_addr=127.0.0.1:8080",
  },
  udp: {
    label: "UDP 隧道",
    text: "[udp]\nmode=udp\nserver_port=12253\ntarget_addr=10.0.0.2:53",
  },
  web: {
    label: "HTTP 域名",
    text: "[web1]\nhost=app.example.com\ntarget_addr=127.0.0.1:8080\nscheme=all",
  },
  socks5: {
    label: "SOCKS5",
    text: "[socks5]\nmode=socks5\nserver_port=19009\nbasic_username=user\nbasic_password=pass",
  },
  p2p: {
    label: "P2P",
    text: "[p2p_ssh]\nmode=p2p\npassword=change-me\ntarget_addr=10.0.0.2:22\nfallback_secret=true",
  },
  file: {
    label: "文件服务",
    text: "[file]\nmode=file\nserver_port=9100\nlocal_path=/Users/you/share\nstrip_pre=/web/\nread_only=false",
  },
  health: {
    label: "健康检查",
    text: "[health_check_web]\nhealth_check_timeout=1\nhealth_check_max_failed=3\nhealth_check_interval=1\nhealth_check_type=http\nhealth_check_target=127.0.0.1:8080",
  },
};

function appendSnippet(key: string): void {
  const snippet = snippets[key];
  if (!snippet) return;
  const current = draft.value.extraSections?.trimEnd() || "";
  const existing = new Set(
    Array.from(current.matchAll(/^\[([^\]]+)\]/gm), (m) => m[1].trim()),
  );
  const text = snippet.text.replace(/^\[([^\]]+)\]/, (_, base: string) => {
    const clean = base.trim();
    if (!existing.has(clean)) return `[${clean}]`;
    let n = 2;
    while (existing.has(`${clean}_${n}`)) n++;
    return `[${clean}_${n}]`;
  });
  draft.value.extraSections = (current ? current + "\n\n" : "") + text;
}

function revertDraft(): void {
  reset(props.profile);
  emit("clearErrors");
}

function saveAndRefreshPreview(): void {
  pendingPreviewRefresh.value = true;
  save();
}

function applyCommandProfile(p: Profile): void {
  revealKey.value = false;
  revealAdmitKey.value = false;
  fillProfileFromCommand(draft.value, p);
  emit("clearErrors");
}

function save(): void {
  attempted.value = true;
  if (Object.keys(localErrors.value).length) {
    pendingPreviewRefresh.value = false;
    const firstMsg = Object.values(localErrors.value)[0];
    app.toast("warn", "请先完善必填项", firstMsg);
    void focusInvalid(localErrors.value);
    return;
  }
  emit("save", JSON.parse(JSON.stringify(draft.value)) as Profile);
}

function onKeydown(event: KeyboardEvent): void {
  if (document.querySelector('[role="dialog"][aria-modal="true"]')) return;
  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "s") {
    event.preventDefault();
    save();
  }
}

onMounted(() => {
  window.addEventListener("keydown", onKeydown);
});

onUnmounted(() => {
  window.removeEventListener("keydown", onKeydown);
});

function markSaved(saved?: Profile): void {
  if (saved) {
    draft.value = JSON.parse(JSON.stringify(saved)) as Profile;
  }
  attempted.value = false;
  touched.value = {};
  snapshot.value = JSON.stringify(draft.value);
  emit("dirty", false);
  if (pendingPreviewRefresh.value || tab.value === "preview") {
    pendingPreviewRefresh.value = false;
    previewRevision.value++;
  }
}

defineExpose({ markSaved });

watch(
  [tab, revealPreview, () => props.profile.id, previewRevision],
  async ([activeTab, reveal, id], _, onCleanup) => {
    preview.value = null;
    previewError.value = "";
    previewLoading.value = false;
    if (activeTab !== "preview" || !id) {
      revealPreview.value = false;
      return;
    }
    let stale = false;
    onCleanup(() => {
      stale = true;
    });
    previewLoading.value = true;
    try {
      const next = await backend.previewConfig(id, reveal);
      if (!stale) preview.value = next;
    } catch (err) {
      if (!stale) previewError.value = errorMessage(err);
    } finally {
      if (!stale) previewLoading.value = false;
    }
  },
);

const sections = [
  { id: "basic" as Tab, label: "基础" },
  { id: "network" as Tab, label: "网络" },
  { id: "advanced" as Tab, label: "高级" },
  { id: "extensions" as Tab, label: "扩展段落" },
  { id: "preview" as Tab, label: "配置预览" },
];

function navigateTabs(event: KeyboardEvent): void {
  if (!["ArrowLeft", "ArrowRight", "Home", "End"].includes(event.key)) return;
  event.preventDefault();
  const currentIndex = sections.findIndex(
    (section) => section.id === tab.value,
  );
  const nextIndex =
    event.key === "Home"
      ? 0
      : event.key === "End"
        ? sections.length - 1
        : (currentIndex +
            (event.key === "ArrowRight" ? 1 : -1) +
            sections.length) %
          sections.length;
  const next = sections[nextIndex];
  tab.value = next.id;
  document.getElementById("profile-tab-" + next.id)?.focus();
}
</script>

<template>
  <div class="editor">
    <header class="editor-head">
      <div class="editor-title">
        <div class="row">
          <h2 class="ellipsis" :title="draft.name">
            {{ draft.name || (isNew ? "新建连接" : "未命名连接") }}
          </h2>
          <StatusBadge :state="runtime.state" compact />
          <span v-if="active && pendingRestart" class="badge badge-warn">
            <TriangleAlert :size="11" /> 配置待重启生效
          </span>
          <span v-if="dirty" class="dirty-mark">未保存</span>
        </div>
        <p class="mono small" :title="draft.server">
          {{ draft.server || "等待填写服务端地址" }}
        </p>
      </div>
      <div class="editor-actions">
        <button
          v-if="!active"
          class="btn btn-secondary btn-sm"
          type="button"
          :disabled="isNew || saving || actionBusy"
          @click="emit('start')"
        >
          <span v-if="actionBusy" class="spinner" />
          <Play v-else :size="13" fill="currentColor" />
          {{ actionBusy ? "启动中" : "启动" }}
        </button>
        <template v-else>
          <button
            class="btn btn-secondary btn-sm"
            type="button"
            :disabled="processLocked"
            @click="emit('stop')"
          >
            <span v-if="actionBusy" class="spinner" />
            <Square v-else :size="12" fill="currentColor" />
            {{ actionBusy ? "处理中" : "停止" }}
          </button>
          <button
            class="btn btn-ghost btn-sm"
            type="button"
            :disabled="processLocked"
            @click="emit('restart')"
          >
            <RotateCw :size="13" /> 重启
          </button>
        </template>
        <button
          class="btn btn-ghost btn-sm"
          type="button"
          :disabled="isNew || saving"
          @click="emit('logs')"
        >
          <TerminalSquare :size="13" /> 日志
        </button>
        <button
          class="btn btn-ghost btn-sm"
          type="button"
          :disabled="isNew || saving"
          @click="emit('duplicate')"
        >
          <Copy :size="13" /> 复制
        </button>
        <span class="action-sep" aria-hidden="true" />
        <button
          class="btn btn-ghost btn-sm danger-icon"
          type="button"
          :disabled="isNew || saving"
          @click="emit('delete')"
        >
          <Trash2 :size="13" /> 删除
        </button>
      </div>
    </header>

    <div v-if="statusError && runtime.state === 'error'" class="status-error">
      <TriangleAlert :size="14" />
      <span class="ellipsis" :title="statusError">{{ statusError }}</span>
      <button
        class="btn btn-ghost btn-sm"
        type="button"
        :disabled="processLocked"
        @click="emit('restart')"
      >
        重试
      </button>
    </div>

    <nav
      class="tabs"
      role="tablist"
      aria-label="配置分区"
      @keydown="navigateTabs"
    >
      <button
        v-for="section in sections"
        :key="section.id"
        :id="'profile-tab-' + section.id"
        :aria-selected="tab === section.id"
        :aria-controls="
          tab === section.id ? 'profile-panel-' + section.id : undefined
        "
        :tabindex="tab === section.id ? 0 : -1"
        role="tab"
        type="button"
        class="tab"
        :class="{ active: tab === section.id }"
        @click="tab = section.id"
      >
        {{ section.label }}
        <span
          v-if="tabHasError(section.id)"
          class="tab-error-dot"
          aria-label="包含未完善项"
        />
      </button>
    </nav>

    <div ref="editorBody" class="editor-body">
      <section
        v-if="tab === 'basic'"
        id="profile-panel-basic"
        role="tabpanel"
        aria-labelledby="profile-tab-basic"
        tabindex="0"
        class="form-section"
      >
        <div class="form-section-head">
          <h3>连接身份</h3>
          <p>服务端地址、vkey 和连接方式来自 NPS 管理台客户端页面。</p>
        </div>
        <CommandFill v-if="isNew" @parsed="applyCommandProfile" />
        <div class="field-grid">
          <FormField
            label="档案名称"
            required
            :error="errors.name"
            html-for="pf-name"
          >
            <input
              id="pf-name"
              v-model="draft.name"
              class="input"
              required
              :aria-invalid="errors.name ? 'true' : 'false'"
              :aria-describedby="errors.name ? 'pf-name-error' : undefined"
              placeholder="例如：公司跳板"
              maxlength="64"
              @blur="touch('name')"
            />
          </FormField>
          <FormField
            label="连接方式"
            required
            :error="errors.connType"
            html-for="pf-type"
            hint="默认选 auto 自动协商；若服务端固定协议，请按管理台提示选择。"
          >
            <select
              id="pf-type"
              v-model="draft.connType"
              class="select"
              required
              :aria-invalid="errors.connType ? 'true' : 'false'"
              :aria-describedby="
                errors.connType ? 'pf-type-error' : 'pf-type-hint'
              "
              @blur="touch('connType')"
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
          <div
            v-if="showAdmitKey(draft) || showSubprotocol(draft)"
            class="launch-options span-2"
          >
            <h3>launch 地址参数</h3>
            <p>自动协商与 WebSocket 参数会继续保留在生成的 server_addr 中。</p>
            <FormField
              v-if="showSubprotocol(draft)"
              label="WebSocket 子协议"
              optional
              html-for="pf-subprotocol"
              :error="errors.subprotocol"
              hint="WebSocket 握手子协议，按服务端配置填写（常见为 binary）。"
            >
              <input
                id="pf-subprotocol"
                v-model="draft.subprotocol"
                class="input mono"
                :aria-invalid="errors.subprotocol ? 'true' : 'false'"
                :aria-describedby="
                  errors.subprotocol
                    ? 'pf-subprotocol-error'
                    : 'pf-subprotocol-hint'
                "
                placeholder="binary"
                spellcheck="false"
              />
            </FormField>
            <FormField
              v-if="showAdmitKey(draft)"
              label="准入密钥"
              optional
              html-for="pf-admitkey"
              :error="errors.admitKey"
              hint="服务端开启准入校验时分配的附加密钥，保存在本机配置中且预览默认隐藏。"
            >
              <div class="input-affix">
                <input
                  id="pf-admitkey"
                  v-model="draft.admitKey"
                  class="input mono"
                  :aria-invalid="errors.admitKey ? 'true' : 'false'"
                  :aria-describedby="
                    errors.admitKey ? 'pf-admitkey-error' : 'pf-admitkey-hint'
                  "
                  :type="revealAdmitKey ? 'text' : 'password'"
                  autocomplete="new-password"
                  spellcheck="false"
                />
                <button
                  class="affix btn btn-ghost btn-sm btn-icon"
                  type="button"
                  :aria-label="revealAdmitKey ? '隐藏准入密钥' : '显示准入密钥'"
                  @click="revealAdmitKey = !revealAdmitKey"
                >
                  <EyeOff v-if="revealAdmitKey" :size="15" /><Eye
                    v-else
                    :size="15"
                  />
                </button>
              </div>
            </FormField>
          </div>
          <FormField
            class="span-2"
            label="服务端地址"
            required
            :error="errors.server"
            html-for="pf-server"
            hint="填写单个服务端 host:port（TLS 域名可附加 @SNI，WebSocket 可附加 /ws_path）。"
          >
            <input
              id="pf-server"
              v-model="draft.server"
              class="input mono"
              required
              :aria-invalid="errors.server ? 'true' : 'false'"
              :aria-describedby="
                errors.server ? 'pf-server-error' : 'pf-server-hint'
              "
              placeholder="nps.example.com:8024"
              spellcheck="false"
              @blur="touch('server')"
            />
          </FormField>
          <FormField
            class="span-2"
            label="vkey"
            required
            :error="errors.vkey"
            html-for="pf-vkey"
            hint="NPS 客户端唯一认证密钥，保存在本地配置中，不会出现在启动参数里。"
          >
            <div class="input-affix">
              <input
                id="pf-vkey"
                v-model="draft.vkey"
                class="input mono"
                required
                :aria-invalid="errors.vkey ? 'true' : 'false'"
                :aria-describedby="
                  errors.vkey ? 'pf-vkey-error' : 'pf-vkey-hint'
                "
                :type="revealKey ? 'text' : 'password'"
                placeholder="从 NPS 客户端页面复制"
                spellcheck="false"
                autocomplete="off"
                @blur="touch('vkey')"
              />
              <button
                class="affix btn btn-ghost btn-sm btn-icon"
                type="button"
                :aria-label="revealKey ? '隐藏 vkey' : '显示 vkey'"
                @click="revealKey = !revealKey"
              >
                <EyeOff v-if="revealKey" :size="15" />
                <Eye v-else :size="15" />
              </button>
            </div>
          </FormField>
          <FormField label="备注" optional html-for="pf-remark">
            <input
              id="pf-remark"
              v-model="draft.remark"
              class="input"
              placeholder="可选，例如：办公区出口"
              maxlength="120"
            />
          </FormField>
          <FormField
            label="日志等级"
            html-for="pf-log"
            :error="errors.logLevel"
          >
            <select id="pf-log" v-model="draft.logLevel" class="select">
              <option value="debug">debug — 调试细节</option>
              <option value="info">info — 推荐</option>
              <option value="warn">warn — 仅警告</option>
              <option value="error">error — 仅错误</option>
            </select>
          </FormField>
        </div>

        <div class="switch-grid">
          <div
            class="switch-row"
            @click="draft.autoReconnection = !draft.autoReconnection"
          >
            <span>
              <strong>自动重连</strong>
              <small id="desc-pf-reconnect">断线后由 npc 自动恢复连接</small>
            </span>
            <ToggleSwitch
              v-model="draft.autoReconnection"
              label="自动重连"
              described-by="desc-pf-reconnect"
              @click.stop
            />
          </div>
          <div class="switch-row" @click="autoStartModel = !autoStartModel">
            <span>
              <strong>随应用启动</strong>
              <small id="desc-pf-autostart"
                >打开 NPC GUI 时自动启动此档案</small
              >
            </span>
            <ToggleSwitch
              v-model="autoStartModel"
              label="随应用启动"
              described-by="desc-pf-autostart"
              @click.stop
            />
          </div>
        </div>
      </section>

      <section
        v-else-if="tab === 'network'"
        id="profile-panel-network"
        role="tabpanel"
        aria-labelledby="profile-tab-network"
        tabindex="0"
        class="form-section"
      >
        <div class="form-section-head">
          <h3>网络出口</h3>
          <p>代理、DNS、NTP 与断线参数。留空使用 npc 默认值。</p>
        </div>
        <div class="field-grid">
          <FormField
            class="span-2"
            label="代理地址"
            optional
            :error="errors.proxyUrl"
            html-for="pf-proxy"
            hint="支持 socks5://、socks4://、http://、https://；留空直连。"
          >
            <input
              id="pf-proxy"
              v-model="draft.proxyUrl"
              class="input mono"
              :aria-invalid="Boolean(errors.proxyUrl)"
              :aria-describedby="errors.proxyUrl ? 'pf-proxy-error' : undefined"
              placeholder="socks5://user:pass@127.0.0.1:1080"
              spellcheck="false"
            />
          </FormField>
          <FormField
            label="本地出口 IP"
            optional
            :error="errors.localIp"
            html-for="pf-localip"
            hint="多网卡时指定出站源地址。"
          >
            <input
              id="pf-localip"
              v-model="draft.localIp"
              class="input mono"
              :aria-invalid="errors.localIp ? 'true' : 'false'"
              :aria-describedby="
                errors.localIp ? 'pf-localip-error' : 'pf-localip-hint'
              "
              placeholder="192.168.1.20"
              spellcheck="false"
            />
          </FormField>
          <FormField label="DNS 服务器" optional html-for="pf-dns">
            <input
              id="pf-dns"
              v-model="draft.dnsServer"
              class="input mono"
              placeholder="8.8.8.8"
              spellcheck="false"
            />
          </FormField>
          <FormField label="NTP 服务器" optional html-for="pf-ntp">
            <input
              id="pf-ntp"
              v-model="draft.ntpServer"
              class="input mono"
              placeholder="pool.ntp.org"
              spellcheck="false"
            />
          </FormField>
          <FormField
            label="NTP 间隔"
            optional
            html-for="pf-ntp-int"
            :error="errors.ntpInterval"
            hint="分钟，0 表示使用默认。"
          >
            <input
              id="pf-ntp-int"
              v-model.number="draft.ntpInterval"
              class="input mono"
              type="number"
              min="0"
              max="1440"
              :aria-invalid="errors.ntpInterval ? 'true' : 'false'"
              :aria-describedby="
                errors.ntpInterval ? 'pf-ntp-int-error' : 'pf-ntp-int-hint'
              "
            />
          </FormField>
          <FormField
            label="断线超时"
            optional
            html-for="pf-timeout"
            :error="errors.disconnectTimeout"
            hint="秒，0 使用 npc 默认值。"
          >
            <input
              id="pf-timeout"
              v-model.number="draft.disconnectTimeout"
              class="input mono"
              type="number"
              min="0"
              max="86400"
              :aria-invalid="errors.disconnectTimeout ? 'true' : 'false'"
              :aria-describedby="
                errors.disconnectTimeout
                  ? 'pf-timeout-error'
                  : 'pf-timeout-hint'
              "
            />
          </FormField>
        </div>
      </section>

      <section
        v-else-if="tab === 'advanced'"
        id="profile-panel-advanced"
        role="tabpanel"
        aria-labelledby="profile-tab-advanced"
        tabindex="0"
        class="form-section"
      >
        <div class="form-section-head">
          <h3>传输与认证</h3>
          <p>除非服务端明确要求，否则保持默认即可。</p>
        </div>

        <div class="sub-group">
          <h4 class="sub-group-title">传输选项</h4>
          <div class="switch-grid">
            <div class="switch-row" @click="cryptModel = !cryptModel">
              <span
                ><strong>加密传输</strong
                ><small id="desc-pf-crypt"
                  >开启传输加密，推荐公网环境使用</small
                ></span
              >
              <ToggleSwitch
                v-model="cryptModel"
                label="加密传输"
                described-by="desc-pf-crypt"
                @click.stop
              />
            </div>
            <div class="switch-row" @click="compressModel = !compressModel">
              <span
                ><strong>压缩传输</strong
                ><small id="desc-pf-compress"
                  >开启传输压缩以节省带宽，略增 CPU 占用</small
                ></span
              >
              <ToggleSwitch
                v-model="compressModel"
                label="压缩传输"
                described-by="desc-pf-compress"
                @click.stop
              />
            </div>
            <div class="switch-row" @click="skipVerifyModel = !skipVerifyModel">
              <span
                ><strong>跳过 TLS 校验</strong
                ><small id="desc-pf-skipverify"
                  >仅用于自签服务端，存在中间人风险</small
                ></span
              >
              <ToggleSwitch
                v-model="skipVerifyModel"
                label="跳过 TLS 校验"
                described-by="desc-pf-skipverify"
                @click.stop
              />
            </div>
            <div class="switch-row" @click="disableP2pModel = !disableP2pModel">
              <span
                ><strong>禁用 P2P</strong
                ><small id="desc-pf-nop2p"
                  >强制所有流量走服务端中转</small
                ></span
              >
              <ToggleSwitch
                v-model="disableP2pModel"
                label="禁用 P2P"
                described-by="desc-pf-nop2p"
                @click.stop
              />
            </div>
          </div>

          <div class="protocol-row">
            <div class="switch-row compact-row" @click="protoAuto = !protoAuto">
              <span
                ><strong>跟随 npc 默认协议</strong
                ><small id="desc-pf-proto"
                  >一般不需要修改，仅旧版服务端握手不兼容时指定（0–32）</small
                ></span
              >
              <ToggleSwitch
                v-model="protoAuto"
                label="跟随默认协议"
                described-by="desc-pf-proto"
                @click.stop
              />
            </div>
            <input
              v-if="!protoAuto"
              v-model.number="draft.protoVersion"
              class="input mono proto-input"
              type="number"
              min="0"
              max="32"
              aria-label="协议版本"
              :aria-invalid="errors.protoVersion ? 'true' : 'false'"
              :aria-describedby="
                errors.protoVersion ? 'pf-protocol-error' : undefined
              "
            />
          </div>
          <p
            v-if="errors.protoVersion && !protoAuto"
            id="pf-protocol-error"
            class="error-text"
            role="alert"
          >
            {{ errors.protoVersion }}
          </p>
        </div>

        <div class="sub-group">
          <h4 class="sub-group-title">限流与保活</h4>
          <div class="field-grid">
            <FormField
              label="最大连接数"
              optional
              html-for="pf-maxconn"
              :error="(draft.maxConn ?? 0) < 0 ? errors.__limits : ''"
              hint="0 表示不限制。"
            >
              <input
                id="pf-maxconn"
                v-model.number="draft.maxConn"
                class="input mono"
                type="number"
                min="0"
              />
            </FormField>
            <FormField
              label="速率限制"
              optional
              html-for="pf-rate"
              :error="(draft.rateLimit ?? 0) < 0 ? errors.__limits : ''"
              hint="单位以服务端配置为准（通常为 KB/s），0 表示不限制。"
            >
              <input
                id="pf-rate"
                v-model.number="draft.rateLimit"
                class="input mono"
                type="number"
                min="0"
              />
            </FormField>
            <FormField
              label="流量限制"
              optional
              html-for="pf-flow"
              :error="(draft.flowLimit ?? 0) < 0 ? errors.__limits : ''"
              hint="0 表示不限制。"
            >
              <input
                id="pf-flow"
                v-model.number="draft.flowLimit"
                class="input mono"
                type="number"
                min="0"
              />
            </FormField>
            <FormField
              label="保活周期"
              optional
              html-for="pf-keepalive"
              :error="(draft.keepalive ?? 0) < 0 ? errors.__limits : ''"
              hint="秒，0 使用 npc 默认值。"
            >
              <input
                id="pf-keepalive"
                v-model.number="draft.keepalive"
                class="input mono"
                type="number"
                min="0"
              />
            </FormField>
          </div>
        </div>

        <div class="sub-group">
          <h4 class="sub-group-title">代理认证与调试</h4>
          <div class="field-grid">
            <FormField
              label="socks / web 用户名"
              optional
              html-for="pf-webuser"
            >
              <input
                id="pf-webuser"
                v-model="draft.webUsername"
                class="input"
                placeholder="可选"
                autocomplete="off"
              />
            </FormField>
            <FormField label="socks / web 密码" optional html-for="pf-webpass">
              <div class="input-affix">
                <input
                  id="pf-webpass"
                  v-model="draft.webPassword"
                  class="input"
                  :type="revealWebPass ? 'text' : 'password'"
                  placeholder="可选"
                  autocomplete="new-password"
                />
                <button
                  class="affix btn btn-ghost btn-sm btn-icon"
                  type="button"
                  :aria-label="revealWebPass ? '隐藏密码' : '显示密码'"
                  @click="revealWebPass = !revealWebPass"
                >
                  <EyeOff v-if="revealWebPass" :size="14" />
                  <Eye v-else :size="14" />
                </button>
              </div>
            </FormField>
            <FormField
              label="Basic 认证用户名"
              optional
              html-for="pf-basicuser"
            >
              <input
                id="pf-basicuser"
                v-model="draft.basicUsername"
                class="input"
                placeholder="可选"
                autocomplete="off"
              />
            </FormField>
            <FormField label="Basic 认证密码" optional html-for="pf-basicpass">
              <div class="input-affix">
                <input
                  id="pf-basicpass"
                  v-model="draft.basicPassword"
                  class="input"
                  :type="revealBasicPass ? 'text' : 'password'"
                  placeholder="可选"
                  autocomplete="new-password"
                />
                <button
                  class="affix btn btn-ghost btn-sm btn-icon"
                  type="button"
                  :aria-label="revealBasicPass ? '隐藏密码' : '显示密码'"
                  @click="revealBasicPass = !revealBasicPass"
                >
                  <EyeOff v-if="revealBasicPass" :size="14" />
                  <Eye v-else :size="14" />
                </button>
              </div>
            </FormField>
            <FormField
              label="pprof 调试地址"
              optional
              html-for="pf-pprof"
              hint="Go 性能分析监听地址，仅本地调试时填写。"
            >
              <input
                id="pf-pprof"
                v-model="draft.pprofAddr"
                class="input mono"
                placeholder="127.0.0.1:6060"
                spellcheck="false"
              />
            </FormField>
          </div>
        </div>
      </section>

      <section
        v-else-if="tab === 'extensions'"
        id="profile-panel-extensions"
        role="tabpanel"
        aria-labelledby="profile-tab-extensions"
        tabindex="0"
        class="form-section"
      >
        <div class="form-section-head">
          <h3>扩展配置</h3>
          <p>
            原样透传给
            npc.conf。适合网页、TCP/UDP、SOCKS5、P2P、文件服务和健康检查。
          </p>
        </div>

        <FormField
          label="额外 common 键值"
          optional
          :error="errors.extraCommon"
          html-for="pf-extra-common"
          hint="每行 key=value；不能覆盖表单已管理的 server_addr、vkey 等键。"
        >
          <textarea
            id="pf-extra-common"
            v-model="draft.extraCommon"
            class="textarea mono"
            rows="4"
            spellcheck="false"
            placeholder="remark=my-client"
          />
        </FormField>

        <div class="snippet-row">
          <label class="hint" for="pf-snippet-select">插入模板段落：</label>
          <select
            id="pf-snippet-select"
            v-model="selectedSnippet"
            class="select snippet-select"
          >
            <option v-for="(snippet, key) in snippets" :key="key" :value="key">
              {{ snippet.label }}
            </option>
          </select>
          <button
            class="btn btn-secondary btn-sm"
            type="button"
            @click="appendSnippet(selectedSnippet)"
          >
            <Plus :size="13" /> 插入模板
          </button>
        </div>

        <details class="ini-help">
          <summary>INI 段落语法参考</summary>
          <p>
            每个段落以 <code>[隧道名]</code> 开头，后跟
            <code>key=value</code>。禁止定义
            <code>[common]</code> 或重复段落名；常见模式包括
            <code>mode=tcp</code
            >、<code>mode=udp</code>、<code>mode=socks5</code>、<code
              >mode=p2p</code
            >
            和 <code>mode=file</code>。
          </p>
        </details>

        <FormField
          label="额外 INI 段落"
          optional
          :error="errors.extraSections"
          html-for="pf-extra-sections"
          hint="每个段落以 [name] 开头；禁止重复段落和 [common]；相对路径以档案目录为工作目录。"
        >
          <textarea
            id="pf-extra-sections"
            v-model="draft.extraSections"
            class="textarea mono"
            rows="13"
            spellcheck="false"
            placeholder="[tcp]&#10;mode=tcp&#10;server_port=10000&#10;target_addr=127.0.0.1:8080"
          />
        </FormField>

        <div class="extension-note">
          <WandSparkles :size="15" />
          <p>
            扩展段落会在启动时发送给服务端；如果服务端已有同名隧道，可能会提示端口或域名被占用。
          </p>
        </div>
      </section>

      <section
        v-else
        id="profile-panel-preview"
        role="tabpanel"
        aria-labelledby="profile-tab-preview"
        tabindex="0"
        class="form-section preview-section"
      >
        <div class="form-section-head">
          <h3>配置预览</h3>
          <p>预览基于已保存的配置；修改后先保存再刷新。</p>
        </div>
        <div v-if="dirty && !isNew" class="stale-preview-banner" role="status">
          <TriangleAlert :size="14" />
          <span>当前表单有未保存的修改，下方显示上次保存的配置。</span>
          <button
            class="btn btn-secondary btn-sm"
            type="button"
            :disabled="saving"
            @click="saveAndRefreshPreview"
          >
            保存并刷新
          </button>
        </div>
        <div class="preview-toolbar">
          <div class="row">
            <button
              class="btn btn-ghost btn-sm"
              type="button"
              @click="revealPreview = !revealPreview"
            >
              <EyeOff v-if="revealPreview" :size="13" />
              <Eye v-else :size="13" />
              {{ revealPreview ? "隐藏密钥" : "显示密钥" }}
            </button>
            <button
              class="btn btn-ghost btn-sm"
              type="button"
              :disabled="previewLoading"
              @click="previewRevision++"
            >
              <RotateCw :size="13" /> 刷新
            </button>
          </div>
          <button
            class="btn btn-secondary btn-sm"
            type="button"
            :disabled="isNew"
            @click="emit('exportConfig')"
          >
            <Download :size="13" /> 导出配置
          </button>
        </div>
        <div v-if="isNew" class="preview-empty">
          <FileCode2 :size="22" />
          <p>保存档案后即可预览生成的 npc.conf。</p>
        </div>
        <div v-else-if="previewError" class="notice notice-error">
          {{ previewError }}
        </div>
        <div v-else-if="previewLoading" class="preview-empty">
          <span class="spinner" /> 正在生成配置…
        </div>
        <template v-else-if="preview">
          <CodeBlock :code="preview.content" title="npc.conf" />
          <CodeBlock
            :code="preview.command"
            title="启动命令（含配置路径，不含 vkey）"
          />
          <p class="hint mono">{{ preview.path }}</p>
        </template>
      </section>
    </div>

    <footer class="editor-foot">
      <div class="row">
        <span class="hint">{{
          isNew
            ? "保存后会生成独立的 npc.conf。"
            : dirty
              ? `有未保存修改，按 ${modKey}S 可快速保存。`
              : "配置已是最新状态。"
        }}</span>
      </div>
      <div class="row">
        <button
          v-if="dirty && !isNew"
          class="btn btn-ghost"
          type="button"
          :disabled="saving"
          @click="revertDraft"
        >
          重置更改
        </button>
        <button
          class="btn btn-primary"
          type="button"
          :disabled="saving || (!dirty && !isNew)"
          @click="save"
        >
          <span v-if="saving" class="spinner" />
          <Save v-else :size="14" />
          {{ saving ? "正在保存…" : "保存配置" }}
        </button>
      </div>
    </footer>
  </div>
</template>

<style scoped>
.editor {
  display: flex;
  flex-direction: column;
  flex: 1;
  height: 100%;
  min-height: 0;
  overflow: hidden;
}

.editor-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 18px;
  padding: 20px 22px 16px;
  border-bottom: 1px solid var(--border-soft);
}

.editor-title {
  min-width: 0;
  max-width: 100%;
  flex: 1;
}

.editor-title .row {
  flex-wrap: wrap;
  gap: 6px 9px;
}

.editor-title h2 {
  max-width: 100%;
  font-size: 18px;
  font-weight: 650;
  letter-spacing: -0.02em;
}

.editor-title p {
  margin-top: 5px;
  color: var(--text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dirty-mark {
  color: var(--warn);
  font-size: 12px;
  font-weight: 600;
}

.editor-actions {
  display: flex;
  flex: none;
  max-width: 100%;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.editor-actions .btn-icon {
  min-width: 34px;
  min-height: 34px;
}

.action-sep {
  width: 1px;
  height: 18px;
  margin-inline: 2px;
  background: var(--border);
}

.danger-icon {
  color: var(--error);
}

.danger-icon:hover:not(:disabled) {
  color: var(--error);
  background: var(--error-soft);
}

.status-error {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 22px;
  border-bottom: 1px solid var(--error-border);
  background: var(--error-soft);
  color: var(--error);
  font-size: 12px;
}

.status-error span {
  flex: 1;
  min-width: 0;
}

.tabs {
  display: flex;
  gap: 2px;
  padding: 0 22px;
  border-bottom: 1px solid var(--border-soft);
  overflow-x: auto;
  overflow-y: hidden;
  overscroll-behavior-x: contain;
}

.tab {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 11px 10px 10px;
  border: 0;
  background: transparent;
  color: var(--text-3);
  font-size: 13px;
  font-weight: 550;
  white-space: nowrap;
}

.tab-error-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--error);
  flex: none;
}

.tab:hover {
  color: var(--text);
}

.tab:focus-visible {
  outline-offset: -3px;
  border-radius: var(--radius-sm);
}

.tab.active {
  color: var(--text);
}

.tab.active::after {
  content: "";
  position: absolute;
  left: 9px;
  right: 9px;
  bottom: 0;
  height: 2px;
  border-radius: 0;
  background: var(--accent);
}

.editor-body {
  flex: 1;
  min-height: 0;
  scroll-padding-block: 48px;
  padding: 22px 22px 28px;
  overflow-y: auto;
}

.form-section {
  display: flex;
  flex-direction: column;
  gap: 18px;
  max-width: 900px;
}

.form-section-head h3 {
  font-size: 15px;
  font-weight: 650;
}

.form-section-head p {
  margin-top: 4px;
  color: var(--text-2);
  font-size: 13.5px;
}

.launch-options {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px 16px;
  padding: 14px 0;
  border-top: 1px solid var(--border-soft);
  border-bottom: 1px solid var(--border-soft);
}
.launch-options h3 {
  grid-column: 1 / -1;
  font-size: 13px;
}
.launch-options p {
  grid-column: 1 / -1;
  color: var(--text-2);
  font-size: 12px;
  margin-top: -8px;
}

.sub-group {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding-top: 14px;
  border-top: 1px solid var(--border-soft);
}

.sub-group-title {
  font-size: 12.5px;
  font-weight: 650;
  color: var(--text-2);
}

.switch-grid {
  display: flex;
  flex-direction: column;
  border-top: 1px solid var(--border-soft);
}

.switch-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 11px 4px;
  border-bottom: 1px solid var(--border-soft);
  cursor: pointer;
  transition: background var(--speed) var(--ease);
}

.switch-row:hover {
  background: var(--surface-2);
}

.switch-row span:first-child {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.switch-row strong {
  font-size: 13px;
  font-weight: 600;
}

.switch-row small {
  color: var(--text-3);
  font-size: 12px;
  line-height: 1.45;
}

.compact-row {
  flex: 1;
}

.protocol-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.proto-input {
  width: 100px;
}

.snippet-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.snippet-select {
  width: 170px;
  min-height: 30px;
  padding-block: 4px;
  font-size: 12px;
}

.ini-help {
  color: var(--text-3);
  font-size: 12px;
}

.ini-help summary {
  cursor: pointer;
  width: fit-content;
}

.ini-help p {
  margin-top: 6px;
  line-height: 1.6;
}

.ini-help code {
  font-family: var(--font-mono);
  color: var(--text-2);
}

.extension-note {
  display: flex;
  gap: 9px;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--accent-2-soft);
  color: var(--accent-2);
  font-size: 12px;
  line-height: 1.5;
}

.extension-note p {
  color: var(--text-2);
}

.preview-section {
  max-width: 100%;
}

.preview-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.preview-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 9px;
  min-height: 180px;
  color: var(--text-3);
  border: 1px dashed var(--border);
  border-radius: var(--radius-md);
  font-size: 12px;
}

.notice-error {
  overflow-wrap: anywhere;
  padding: 10px 12px;
  border: 1px solid var(--error-border);
  border-radius: var(--radius-sm);
  background: var(--error-soft);
  color: var(--error);
  font-size: 12px;
}

.stale-preview-banner {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 10px 12px;
  border: 1px solid var(--warn-border);
  border-radius: var(--radius-sm);
  background: var(--warn-soft);
  color: var(--warn);
  font-size: 12px;
}

.stale-preview-banner span {
  flex: 1;
}

.editor-foot {
  flex: none;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 13px 22px;
  border-top: 1px solid var(--border);
  background: var(--surface);
}

[data-theme="light"] .editor-foot {
  background: var(--surface);
}

@media (max-height: 760px) and (min-width: 901px) {
  .editor-head {
    padding-block: 14px 12px;
  }
  .editor-body {
    padding-block: 16px;
  }
  .form-section {
    gap: 14px;
  }
  .field-grid {
    row-gap: 12px;
  }
}

@media (max-width: 1190px) {
  .editor-head {
    flex-direction: column;
    gap: 12px;
  }

  .switch-grid {
    grid-template-columns: 1fr;
  }
  .launch-options {
    grid-template-columns: 1fr;
  }

  .editor-actions {
    justify-content: flex-start;
  }

  .action-sep {
    display: none;
  }

  .editor-foot,
  .editor-head,
  .editor-body,
  .tabs {
    padding-inline: 16px;
  }
}

@media (max-width: 420px) {
  .editor-actions .btn {
    gap: 4px;
    padding-inline: 6px;
  }

  .tab {
    padding-inline: 7px;
  }

  .preview-section .hint {
    overflow-wrap: anywhere;
  }
}
</style>
