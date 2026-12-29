<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import {
  LayoutDashboard,
  Cable,
  TerminalSquare,
  Settings2,
  Sun,
  Moon,
  Monitor,
  Keyboard,
  ScanLine,
  TriangleAlert,
  Download,
  RotateCw,
} from "lucide-vue-next";
import { useAppStore } from "@/stores/app";
import { useProfilesStore } from "@/stores/profiles";
import { useRuntimesStore } from "@/stores/runtimes";
import { useLogsStore } from "@/stores/logs";
import { formatPercent } from "@/lib/format";
import BrandMark from "./BrandMark.vue";
import ModalDialog from "@/components/ui/ModalDialog.vue";
import ImportCommandDialog from "@/components/profiles/ImportCommandDialog.vue";

const app = useAppStore();
const profiles = useProfilesStore();
const runtimes = useRuntimesStore();
const logs = useLogsStore();
const route = useRoute();
const router = useRouter();
const changingTheme = ref(false);
const shortcutsOpen = ref(false);
const quickImportOpen = ref(false);

const nav = [
  { name: "dashboard", label: "总览", icon: LayoutDashboard, to: "/" },
  { name: "profiles", label: "连接", icon: Cable, to: "/profiles" },
  { name: "logs", label: "日志", icon: TerminalSquare, to: "/logs" },
  { name: "settings", label: "设置", icon: Settings2, to: "/settings" },
];

const current = computed(() => String(route.name || "dashboard"));
const themeLabel = computed(() =>
  app.theme === "light" ? "明色" : app.theme === "dark" ? "暗色" : "跟随系统",
);
const themeShortLabel = computed(() =>
  app.theme === "light" ? "明色" : app.theme === "dark" ? "暗色" : "系统",
);
const settingsAlertTitle = computed(() => {
  if (!app.binary) return "尚未配置 npc 核心";
  if (app.updateDownloading) return "正在下载客户端更新";
  if (app.updateReady) return "客户端新版本已就绪，点击重启更新";
  if (app.updateAvailable) return "发现客户端新版本";
  return undefined;
});

const obiUpdatePill = computed(() => {
  if (app.updateDownloading) {
    if (app.updateCanceling) {
      return {
        kind: "downloading" as const,
        label: "取消中",
        title: "正在取消客户端更新下载，点击查看详情",
      };
    }
    const p = app.activeUpdateProgress;
    const isTransfer =
      (p?.total ?? 0) > 0 &&
      !(p?.stage || "").includes("校验") &&
      !(p?.stage || "").includes("解压");
    return {
      kind: "downloading" as const,
      label: isTransfer ? `更新 ${formatPercent(p?.percent)}` : p?.stage || "更新中",
      title: "正在下载客户端更新，点击查看进度",
    };
  }
  if (app.updateReady) {
    const v = app.update.stagedVersion || app.update.latest?.version || "";
    return {
      kind: "ready" as const,
      label: v ? `重启更新 v${v}` : "重启更新",
      title: "新版本已校验就绪，点击前往安装",
    };
  }
  if (app.updateApplying) {
    return {
      kind: "applying" as const,
      label: "正在更新",
      title: "正在替换应用文件并准备重启",
    };
  }
  return null;
});

async function openUpdateSection(): Promise<void> {
  if (route.name !== "settings") {
    await router.push("/settings");
  }
  await nextTick();
  const target = document.getElementById("settings-maintenance");
  if (target) {
    target.scrollIntoView({ behavior: "smooth", block: "start" });
  } else {
    document.querySelector<HTMLElement>("main.main")?.scrollTo({ top: 0, behavior: "smooth" });
  }
}

async function applyTheme(next: string): Promise<boolean> {
  changingTheme.value = true;
  try {
    const result = await app.patchSettings({ theme: next });
    if (!result.ok) {
      app.toast("error", "外观保存失败", result.message);
      return false;
    }
    return true;
  } finally {
    changingTheme.value = false;
  }
}

async function cycleTheme(): Promise<void> {
  const order = ["system", "light", "dark"];
  const next = order[(order.indexOf(app.theme) + 1) % order.length];
  await applyTheme(next);
}

function triggerQuickImport(): void {
  if (current.value === "profiles" && profiles.items.length > 0) {
    profiles.requestImportDialog();
    return;
  }
  quickImportOpen.value = true;
}

async function onQuickImported(id: string): Promise<void> {
  quickImportOpen.value = false;
  await app.refresh();
  if (id) {
    profiles.select(id);
    if (current.value === "profiles") {
      await router.replace({ name: "profiles", query: { id } });
    }
  }
}

function onGlobalKeydown(event: KeyboardEvent): void {
  if (document.querySelector('[role="dialog"][aria-modal="true"]')) return;
  const target = event.target as HTMLElement | null;
  const typing = Boolean(
    target &&
      (target.tagName === "INPUT" ||
        target.tagName === "TEXTAREA" ||
        target.tagName === "SELECT" ||
        target.isContentEditable),
  );
  if (
    !typing &&
    (event.metaKey || event.ctrlKey) &&
    !event.altKey &&
    !event.shiftKey
  ) {
    const idx = Number(event.key) - 1;
    if (idx >= 0 && idx < nav.length) {
      event.preventDefault();
      void router.push(nav[idx].to);
      return;
    }
  }
  if (!typing && event.key === "?" && !event.metaKey && !event.ctrlKey) {
    event.preventDefault();
    shortcutsOpen.value = !shortcutsOpen.value;
  }
}

onMounted(() => {
  window.addEventListener("keydown", onGlobalKeydown);
});

onUnmounted(() => {
  window.removeEventListener("keydown", onGlobalKeydown);
});
</script>

<template>
  <div class="shell">
    <header class="obi-bar">
      <div class="obi-inner">
        <RouterLink class="brand" to="/" aria-label="NPC GUI 总览">
          <BrandMark :size="34" />
          <span class="brand-copy">
            <strong>NPC GUI</strong>
            <small class="mono">
              GUI v{{ app.version }} ·
              {{ app.binary?.version ? "npc v" + app.binary.version : "npc 待配置" }}
            </small>
          </span>
        </RouterLink>

        <nav class="obi-nav" aria-label="主导航">
          <RouterLink
            v-for="item in nav"
            :key="item.name"
            :to="item.to"
            class="obi-nav-item"
            :class="{ active: current === item.name }"
            :aria-current="current === item.name ? 'page' : undefined"
            :title="item.name === 'settings' ? settingsAlertTitle : undefined"
          >
            <component :is="item.icon" :size="16" :stroke-width="2" aria-hidden="true" />
            <span>{{ item.label }}</span>
            <span
              v-if="item.name === 'dashboard' && profiles.items.length"
              class="obi-count mono"
            >{{ profiles.items.length }}</span>
            <span
              v-if="item.name === 'logs' && logs.all.length"
              class="obi-count mono"
            >{{ logs.all.length > 999 ? "999+" : logs.all.length }}</span>
            <span
              v-if="
                item.name === 'settings' &&
                (app.updateAvailable || app.updateDownloading || !app.binary)
              "
              class="obi-alert-dot"
              :class="{ 'is-missing': !app.binary }"
              aria-hidden="true"
            />
            <span
              v-if="
                item.name === 'settings' &&
                (app.updateAvailable || app.updateDownloading || !app.binary)
              "
              class="sr-only"
            >
              {{
                !app.binary
                  ? "（尚未配置 npc 核心）"
                  : app.updateDownloading
                    ? "（正在下载更新）"
                    : app.updateReady
                      ? "（新版本已就绪）"
                      : "（有可用更新）"
              }}
            </span>
          </RouterLink>
        </nav>

        <div class="obi-right">
          <button
            v-if="obiUpdatePill"
            type="button"
            class="obi-update-pill mono"
            :class="'is-' + obiUpdatePill.kind"
            :title="obiUpdatePill.title"
            :aria-label="obiUpdatePill.title"
            @click="openUpdateSection"
          >
            <Download
              v-if="obiUpdatePill.kind === 'downloading'"
              :size="13"
              aria-hidden="true"
            />
            <RotateCw
              v-else
              :size="13"
              :class="{ 'spin-slow': obiUpdatePill.kind === 'applying' }"
              aria-hidden="true"
            />
            <span class="obi-update-label">{{ obiUpdatePill.label }}</span>
          </button>

          <RouterLink
            :to="runtimes.errorCount ? '/logs' : '/'"
            class="pulse-strip mono"
            :aria-label="
              '连接状态：' +
              runtimes.onlineCount +
              ' 活跃，' +
              runtimes.errorCount +
              ' 异常'
            "
          >
            <span class="pulse-dot is-ok" aria-hidden="true" />
            <span>{{ runtimes.onlineCount }} 活跃</span>
            <template v-if="runtimes.errorCount > 0">
              <span class="pulse-sep" aria-hidden="true">·</span>
              <span class="pulse-err-badge">
                <TriangleAlert :size="12" aria-hidden="true" />
                <span>{{ runtimes.errorCount }} 异常</span>
              </span>
            </template>
          </RouterLink>

          <button
            class="obi-tool-btn"
            type="button"
            :disabled="changingTheme || app.settingsSaving"
            :aria-label="'切换外观，当前：' + themeLabel"
            :title="'外观：' + themeLabel + '（点击切换）'"
            @click="cycleTheme"
          >
            <Sun v-if="app.theme === 'light'" :size="15" aria-hidden="true" />
            <Moon v-else-if="app.theme === 'dark'" :size="15" aria-hidden="true" />
            <Monitor v-else :size="15" aria-hidden="true" />
            <span class="tool-label">{{ themeShortLabel }}</span>
          </button>

          <button
            class="obi-tool-btn obi-icon-only"
            type="button"
            aria-label="快捷键说明"
            title="快捷键说明 (?)"
            @click="shortcutsOpen = true"
          >
            <Keyboard :size="15" aria-hidden="true" />
          </button>

          <button
            class="obi-cta"
            type="button"
            :disabled="profiles.importCommitInFlight"
            @click="triggerQuickImport"
          >
            <ScanLine :size="14" aria-hidden="true" />
            <span>导入命令</span>
          </button>
        </div>
      </div>
    </header>

    <main class="main"><RouterView /></main>

    <ImportCommandDialog
      :open="quickImportOpen"
      @close="quickImportOpen = false"
      @imported="onQuickImported"
    />

    <ModalDialog
      :open="shortcutsOpen"
      title="键盘快捷键"
      subtitle="在非输入状态下可直接按键触发。"
      width="460px"
      @close="shortcutsOpen = false"
    >
      <dl class="shortcut-list">
        <div>
          <dt>切换主视图 <small>全局</small></dt>
          <dd class="mono">⌘ / Ctrl + 1–4</dd>
        </div>
        <div>
          <dt>保存连接配置 <small>连接页</small></dt>
          <dd class="mono">⌘ / Ctrl + S</dd>
        </div>
        <div>
          <dt>解析启动命令 <small>导入区</small></dt>
          <dd class="mono">⌘ / Ctrl + Enter</dd>
        </div>
        <div>
          <dt>聚焦搜索框 <small>连接 / 日志页</small></dt>
          <dd class="mono">/ 或 ⌘ / Ctrl + F</dd>
        </div>
        <div>
          <dt>跳转搜索命中 <small>日志页</small></dt>
          <dd class="mono">Enter / Shift+Enter</dd>
        </div>
        <div>
          <dt>跳至下一条错误 <small>日志页</small></dt>
          <dd class="mono">E</dd>
        </div>
        <div>
          <dt>打开快捷键说明 <small>全局</small></dt>
          <dd class="mono">?</dd>
        </div>
      </dl>
      <template #footer>
        <button class="btn btn-secondary" type="button" @click="shortcutsOpen = false">
          关闭
        </button>
      </template>
    </ModalDialog>
  </div>
</template>

<style scoped>
.shell {
  display: flex;
  flex-direction: column;
  height: 100vh;
  overflow: hidden;
  background: var(--bg);
}

.obi-bar {
  flex: none;
  height: var(--obi-height);
  background: var(--obi-bg);
  color: var(--obi-text);
  border-bottom: 2px solid var(--obi-border);
  z-index: 30;
}

.obi-inner {
  width: 100%;
  height: 100%;
  max-width: var(--content-max);
  margin: 0 auto;
  padding: 0 32px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 11px;
  color: var(--obi-text);
  text-decoration: none;
  flex: none;
}

.brand:hover {
  text-decoration: none;
}

.brand-copy {
  display: flex;
  flex-direction: column;
  gap: 1px;
  white-space: nowrap;
}

.brand-copy strong {
  font-family: var(--font-display);
  font-size: 17px;
  font-weight: 800;
  letter-spacing: 0.03em;
  line-height: 1.1;
}

.brand-copy small {
  color: var(--obi-text-muted);
  font-size: 11px;
  letter-spacing: 0.02em;
}

.obi-nav {
  display: flex;
  align-items: stretch;
  height: 100%;
  gap: 2px;
}

.obi-nav-item {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 0 18px;
  color: var(--obi-text-muted);
  font-size: 13.5px;
  font-weight: 700;
  white-space: nowrap;
  text-decoration: none;
  border-bottom: 4px solid transparent;
  transition:
    background var(--speed) var(--ease),
    color var(--speed) var(--ease),
    border-color var(--speed) var(--ease);
}

.obi-nav-item:hover {
  background: rgb(23 22 20 / 16%);
  color: var(--obi-text);
  text-decoration: none;
}

.obi-nav-item.active {
  background: var(--obi-active-bg);
  color: var(--obi-active-text);
  border-bottom-color: var(--obi-active-bar);
}

.obi-nav-item:focus-visible,
.obi-tool-btn:focus-visible,
.obi-update-pill:focus-visible,
.obi-cta:focus-visible,
.pulse-strip:focus-visible,
.brand:focus-visible {
  outline: 2px solid #ffffff;
  outline-offset: -3px;
}

.obi-count {
  padding: 1px 6px;
  border-radius: 2px;
  background: rgb(23 22 20 / 34%);
  color: #ffffff;
  font-size: 11px;
  font-weight: 700;
  line-height: 1.4;
}

.obi-nav-item.active .obi-count {
  background: rgb(229 160 26 / 22%);
  color: var(--obi-active-bar);
}

.obi-alert-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #ffcf56;
  flex: none;
}

.obi-alert-dot.is-missing {
  background: #ffffff;
  box-shadow: 0 0 0 2px #171614;
}

.obi-right {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: none;
}

.obi-update-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 34px;
  max-width: 180px;
  padding: 0 11px;
  border-radius: var(--radius-sm);
  border: 1.5px solid #171614;
  background: #171614;
  color: #ffffff;
  font-size: 12px;
  font-weight: 700;
  white-space: nowrap;
  text-decoration: none;
  transition: background var(--speed) var(--ease);
}

.obi-update-label {
  overflow: hidden;
  text-overflow: ellipsis;
}

.obi-update-pill:hover {
  background: #2b2926;
  text-decoration: none;
}

.obi-update-pill.is-ready {
  border-color: var(--obi-active-bar);
  color: var(--obi-active-bar);
}

.obi-update-pill.is-downloading {
  border-color: var(--obi-pill-border);
  background: var(--obi-pill-bg);
  color: var(--obi-text);
}

.obi-update-pill.is-downloading:hover {
  background: rgb(23 22 20 / 48%);
}

.spin-slow {
  animation: spin 2s linear infinite;
}

.pulse-strip {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 34px;
  padding: 0 11px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--obi-pill-border);
  background: var(--obi-pill-bg);
  color: var(--obi-text);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  text-decoration: none;
}

.pulse-strip:hover {
  background: rgb(23 22 20 / 42%);
  text-decoration: none;
}

.pulse-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex: none;
}

.pulse-dot.is-ok {
  background: #4ef0aa;
}

.pulse-err-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 6px;
  border-radius: 2px;
  background: #ffffff;
  color: #b42614;
  font-weight: 800;
}

.pulse-sep {
  opacity: 0.65;
}

.obi-tool-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  min-width: 34px;
  min-height: 34px;
  padding: 0 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--obi-pill-border);
  background: var(--obi-pill-bg);
  color: var(--obi-text);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  transition: background var(--speed) var(--ease);
}

.obi-tool-btn:hover:not(:disabled) {
  background: rgb(23 22 20 / 42%);
}

.obi-icon-only {
  padding: 0;
}

.obi-cta {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 36px;
  padding: 0 14px;
  border-radius: var(--radius-sm);
  border: 1.5px solid #171614;
  background: #171614;
  color: #ffffff;
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
  transition:
    background var(--speed) var(--ease),
    transform var(--speed) var(--ease);
}

.obi-cta:hover:not(:disabled) {
  background: #2b2926;
}

.obi-cta:active:not(:disabled) {
  transform: translateY(1px);
}

.obi-cta:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.main {
  flex: 1;
  overflow: auto;
  min-width: 0;
  min-height: 0;
}

.shortcut-list {
  display: flex;
  flex-direction: column;
  margin: 0;
}

.shortcut-list > div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 9px 0;
  border-bottom: 1px solid var(--border-soft);
  font-size: 13px;
}

.shortcut-list > div:last-child {
  border-bottom: 0;
}

.shortcut-list dt {
  display: flex;
  align-items: baseline;
  gap: 8px;
  color: var(--text);
  font-weight: 600;
}

.shortcut-list dt small {
  color: var(--text-3);
  font-size: 11.5px;
  font-weight: 500;
}

.shortcut-list dd {
  margin: 0;
  padding: 2px 7px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--surface-2);
  color: var(--text);
  font-size: 12px;
  white-space: nowrap;
}

@media (max-width: 1160px) {
  .brand-copy small,
  .pulse-strip {
    display: none;
  }
}

@media (max-width: 860px) {
  .obi-inner {
    padding: 0 24px;
    gap: 10px;
  }

  .obi-nav-item {
    padding: 0 12px;
    font-size: 13px;
  }

  .obi-count,
  .tool-label {
    display: none;
  }

  .obi-cta {
    padding: 0 11px;
    font-size: 12.5px;
  }
}

@media (max-width: 760px) {
  .obi-inner {
    padding: 0 16px;
  }
}

@media (max-width: 560px) {
  .obi-bar {
    height: 56px;
  }

  .obi-inner {
    padding: 0 16px;
    gap: 8px;
  }

  .brand :deep(.brand-mark) {
    width: 30px !important;
    height: 30px !important;
  }

  .brand-copy strong {
    font-size: 15px;
  }

  .obi-right {
    gap: 6px;
  }

  .obi-tool-btn {
    min-width: 38px;
    min-height: 38px;
    padding: 0 8px;
  }

  .obi-update-pill {
    min-width: 34px;
    min-height: 34px;
    max-width: 108px;
    padding: 0 8px;
    font-size: 11.5px;
  }

  .obi-cta {
    min-height: 38px;
    padding: 0 11px;
    font-size: 12.5px;
  }

  .obi-nav {
    position: fixed;
    inset-inline: 0;
    bottom: 0;
    z-index: 40;
    height: auto;
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 0;
    padding: 0 0 env(safe-area-inset-bottom, 0px);
    background: #171614;
    border-top: 2px solid var(--obi-bg);
  }

  .obi-nav-item {
    flex-direction: column;
    justify-content: center;
    gap: 3px;
    min-height: 54px;
    padding: 6px 4px 4px;
    font-size: 11.5px;
    line-height: 1.2;
    color: #c8c0b3;
    border-bottom: 3px solid transparent;
  }

  .obi-nav-item.active {
    background: var(--obi-bg);
    color: #ffffff;
    border-bottom-color: var(--obi-active-bar);
  }

  .obi-alert-dot {
    position: absolute;
    top: 8px;
    right: 22%;
  }

  .main {
    padding-bottom: 62px;
  }
}

@media (max-width: 440px) {
  .obi-update-pill {
    padding: 0;
    justify-content: center;
  }

  .obi-update-label {
    display: none;
  }
}
</style>
