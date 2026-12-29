<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from "vue";
import {
  BookOpen,
  Check,
  Copy,
  Database,
  FileText,
  Info,
  LogOut,
  Power,
  ShieldCheck,
} from "lucide-vue-next";
import type { Settings } from "@/lib/types";
import { useAppStore } from "@/stores/app";
import { useRuntimesStore } from "@/stores/runtimes";
import UpdateCard from "@/components/update/UpdateCard.vue";
import NpcCorePanel from "@/components/update/NpcCorePanel.vue";
import FormField from "@/components/ui/FormField.vue";
import ToggleSwitch from "@/components/ui/ToggleSwitch.vue";
import ModalDialog from "@/components/ui/ModalDialog.vue";

const app = useAppStore();
const runtimes = useRuntimesStore();
const maxLogInput = ref(app.settings.maxLogLines);
const maxLogError = ref("");
const mirrorInput = ref(app.settings.downloadMirror || "");
const saveStatus = ref<"idle" | "saving" | "saved">("idle");
const activeSection = ref("settings-maintenance");
const diagnostics = ref("");
const diagnosticsOpen = ref(false);
const diagnosticsCopied = ref(false);
let savedTimer: number | null = null;
let scrollTarget: HTMLElement | null = null;
let inFlightSaves = 0;

function syncActiveSection(): void {
  const container = scrollTarget;
  if (
    container &&
    container.scrollHeight - container.scrollTop - container.clientHeight <= 24
  ) {
    activeSection.value = settingsSections[settingsSections.length - 1].id;
    return;
  }
  const navBottom =
    document.querySelector(".settings-nav")?.getBoundingClientRect().bottom ??
    72;
  let current = settingsSections[0].id;
  for (const section of settingsSections) {
    const el = document.getElementById(section.id);
    if (el && el.getBoundingClientRect().top <= navBottom + 28) {
      current = section.id;
    }
  }
  activeSection.value = current;
}

const settingsSections = [
  { id: "settings-maintenance", label: "客户端维护" },
  { id: "settings-preferences", label: "通用偏好" },
  { id: "settings-system", label: "系统集成" },
  { id: "settings-data", label: "数据与诊断" },
];

watch(
  () => app.settings.maxLogLines,
  (val) => {
    maxLogInput.value = val;
  },
);

watch(
  () => app.settings.downloadMirror,
  (val) => {
    mirrorInput.value = val || "";
  },
);

async function commitSetting(patch: Partial<Settings>): Promise<boolean> {
  inFlightSaves++;
  saveStatus.value = "saving";
  if (savedTimer !== null) {
    window.clearTimeout(savedTimer);
    savedTimer = null;
  }
  try {
    const result = await app.patchSettings(patch);
    inFlightSaves = Math.max(0, inFlightSaves - 1);
    if (result.ok) {
      if (inFlightSaves === 0) {
        saveStatus.value = "saved";
        savedTimer = window.setTimeout(() => {
          saveStatus.value = "idle";
          savedTimer = null;
        }, 2400);
      }
      return true;
    }
    if (inFlightSaves === 0) {
      saveStatus.value = "idle";
    }
    app.toast("error", "保存设置失败", result.message);
    return false;
  } catch (err) {
    inFlightSaves = Math.max(0, inFlightSaves - 1);
    if (inFlightSaves === 0) {
      saveStatus.value = "idle";
    }
    app.toast("error", "保存设置失败", String(err));
    return false;
  }
}

async function onSelectChange<K extends "theme" | "defaultLogLevel">(
  key: K,
  event: Event,
): Promise<void> {
  const control = event.target as HTMLSelectElement;
  const ok = await commitSetting({ [key]: control.value } as Partial<Settings>);
  if (!ok) control.value = app.settings[key];
}

async function onToggleChange<
  K extends
    | "autoCheckUpdates"
    | "logToDisk"
    | "confirmOnQuit"
    | "launchAtLogin"
    | "trayEnabled"
    | "minimizeToTray"
    | "notifications",
>(key: K, nextValue: boolean): Promise<void> {
  if (key === "minimizeToTray" && !app.settings.trayEnabled) return;
  await commitSetting({ [key]: nextValue } as Partial<Settings>);
}

async function commitMaxLogLines(): Promise<void> {
  const parsed = Number(maxLogInput.value);
  if (!Number.isInteger(parsed) || parsed < 500 || parsed > 50000) {
    maxLogError.value = "请输入 500 到 50000 之间的整数";
    return;
  }
  maxLogError.value = "";
  maxLogInput.value = parsed;
  if (parsed === app.settings.maxLogLines) return;
  await commitSetting({ maxLogLines: parsed });
}

async function saveMirror(nextMirror: string): Promise<boolean> {
  const trimmed = nextMirror.trim();
  mirrorInput.value = trimmed;
  if (trimmed === (app.settings.downloadMirror || "").trim()) return true;
  return commitSetting({ downloadMirror: trimmed });
}

function requestQuit(): void {
  if (runtimes.runningCount > 0) {
    app.setCloseRequest(runtimes.runningCount);
    return;
  }
  void app.confirmQuit();
}

onMounted(() => {
  scrollTarget = document.querySelector<HTMLElement>("main.main");
  scrollTarget?.addEventListener("scroll", syncActiveSection, { passive: true });
  window.addEventListener("resize", syncActiveSection, { passive: true });
  syncActiveSection();
});

onUnmounted(() => {
  if (savedTimer !== null) window.clearTimeout(savedTimer);
  scrollTarget?.removeEventListener("scroll", syncActiveSection);
  window.removeEventListener("resize", syncActiveSection);
});

async function loadDiagnostics(): Promise<void> {
  diagnostics.value = await app.getDiagnostics();
  diagnosticsOpen.value = true;
  diagnosticsCopied.value = false;
}

async function copyDiagnostics(): Promise<void> {
  if (!diagnostics.value) diagnostics.value = await app.getDiagnostics();
  try {
    await navigator.clipboard.writeText(diagnostics.value);
    diagnosticsCopied.value = true;
    app.toast("success", "诊断信息已复制");
  } catch {
    diagnosticsOpen.value = true;
    app.toast("warn", "无法访问剪贴板", "可以在弹窗中手动复制");
  }
}

function showSettingsSection(id: string): void {
  activeSection.value = id;
  document
    .getElementById(id)
    ?.scrollIntoView({ behavior: "smooth", block: "start" });
}
</script>

<template>
  <div class="page settings-page">
    <header class="page-header">
      <div>
        <h1 class="page-title">设置</h1>
        <p class="page-subtitle">
          客户端更新、NPC 核心版本、日志与本机数据；所有更改均即时自动保存。
        </p>
      </div>
      <span
        class="autosave-status"
        :class="'is-' + saveStatus"
        role="status"
        aria-live="polite"
      >
        <span v-if="saveStatus === 'saving'" class="spinner" />
        <Check v-else-if="saveStatus === 'saved'" :size="13" />
        {{
          saveStatus === "saving"
            ? "正在保存…"
            : saveStatus === "saved"
              ? "已自动保存"
              : "更改自动保存"
        }}
      </span>
    </header>

    <nav class="settings-nav" aria-label="设置分区">
      <div class="nav-tabs">
        <button
          v-for="section in settingsSections"
          :key="section.id"
          class="btn btn-ghost btn-sm nav-pill"
          :class="{ active: activeSection === section.id }"
          :aria-current="activeSection === section.id ? 'location' : undefined"
          type="button"
          @click="showSettingsSection(section.id)"
        >
          {{ section.label }}
        </button>
      </div>
    </nav>

    <div class="settings-stack settings-controls">
      <section id="settings-maintenance" class="settings-maintenance">
        <UpdateCard />
        <NpcCorePanel
          :mirror="mirrorInput"
          :save-mirror="saveMirror"
          @update:mirror="mirrorInput = $event"
        />
      </section>

      <section id="settings-preferences" class="panel preferences">
        <div class="panel-head">
          <div class="row">
            <div class="pref-mark"><ShieldCheck :size="20" /></div>
            <div>
              <h2 class="section-title">通用偏好</h2>
              <p class="section-desc">这些选项保存在本机，不随更新丢失。</p>
            </div>
          </div>
        </div>

        <div class="pref-grid">
          <FormField
            label="界面主题"
            html-for="set-theme"
            hint="立即生效；与顶部外观切换同步。"
          >
            <select
              id="set-theme"
              class="select"
              :value="app.theme"
              :disabled="app.settingsSaving"
              aria-describedby="set-theme-hint"
              @change="onSelectChange('theme', $event)"
            >
              <option value="system">跟随系统</option>
              <option value="light">明色</option>
              <option value="dark">暗色</option>
            </select>
          </FormField>
          <FormField
            label="默认日志等级"
            html-for="set-loglevel"
            hint="新建档案时使用，可单独覆盖。"
          >
            <select
              id="set-loglevel"
              class="select"
              :value="app.settings.defaultLogLevel"
              :disabled="app.settingsSaving"
              aria-describedby="set-loglevel-hint"
              @change="onSelectChange('defaultLogLevel', $event)"
            >
              <option value="debug">debug</option>
              <option value="info">info</option>
              <option value="warn">warn</option>
              <option value="error">error</option>
            </select>
          </FormField>
          <FormField
            label="内存日志上限"
            html-for="set-maxlog"
            :error="maxLogError"
            hint="每个连接保留的最大行数（500–50000），失焦或回车保存。"
          >
            <input
              id="set-maxlog"
              v-model.number="maxLogInput"
              class="input mono"
              type="number"
              min="500"
              max="50000"
              step="500"
              :disabled="app.settingsSaving"
              :aria-invalid="maxLogError ? 'true' : 'false'"
              :aria-describedby="maxLogError ? 'set-maxlog-error' : 'set-maxlog-hint'"
              @blur="commitMaxLogLines"
              @keydown.enter="commitMaxLogLines"
            />
          </FormField>
        </div>

        <div class="switch-list">
          <div
            class="switch-row"
            @click="onToggleChange('autoCheckUpdates', !app.settings.autoCheckUpdates)"
          >
            <span
              ><strong>启动时检查客户端更新</strong
              ><small id="desc-set-updates"
                >最多每 24 小时访问一次 GitHub Releases。</small
              ></span
            >
            <ToggleSwitch
              :model-value="app.settings.autoCheckUpdates"
              label="启动时检查客户端更新"
              described-by="desc-set-updates"
              @update:model-value="onToggleChange('autoCheckUpdates', $event)"
              @click.stop
            />
          </div>
          <div
            class="switch-row"
            @click="onToggleChange('logToDisk', !app.settings.logToDisk)"
          >
            <span
              ><strong>日志落盘</strong
              ><small id="desc-set-disk"
                >将采集到的 npc 日志写入仅当前用户可读的本地文件，按大小轮转。</small
              ></span
            >
            <ToggleSwitch
              :model-value="app.settings.logToDisk"
              label="日志落盘"
              described-by="desc-set-disk"
              @update:model-value="onToggleChange('logToDisk', $event)"
              @click.stop
            />
          </div>
        </div>
      </section>

      <section id="settings-system" class="panel preferences">
        <div class="panel-head">
          <div class="row">
            <div class="pref-mark neutral"><Power :size="20" /></div>
            <div>
              <h2 class="section-title">系统集成</h2>
              <p class="section-desc">
                开机启动、系统托盘、关闭窗口行为与桌面通知；托盘开关在下次启动时生效。
              </p>
            </div>
          </div>
        </div>

        <div class="switch-list">
          <div
            class="switch-row"
            @click="onToggleChange('launchAtLogin', !app.settings.launchAtLogin)"
          >
            <span
              ><strong>开机自启</strong
              ><small id="desc-set-login"
                >登录系统后在后台启动 NPC GUI，可通过托盘唤回窗口。</small
              ></span
            >
            <ToggleSwitch
              :model-value="app.settings.launchAtLogin"
              label="开机自启"
              described-by="desc-set-login"
              @update:model-value="onToggleChange('launchAtLogin', $event)"
              @click.stop
            />
          </div>
          <div
            class="switch-row"
            @click="onToggleChange('trayEnabled', !app.settings.trayEnabled)"
          >
            <span
              ><strong>启用系统托盘</strong
              ><small id="desc-set-tray"
                >在菜单栏或通知区显示 NPC 图标，快速查看状态和启停连接。</small
              ></span
            >
            <ToggleSwitch
              :model-value="app.settings.trayEnabled"
              label="启用系统托盘"
              described-by="desc-set-tray"
              @update:model-value="onToggleChange('trayEnabled', $event)"
              @click.stop
            />
          </div>
          <div
            class="switch-row"
            :class="{ disabled: !app.settings.trayEnabled }"
            @click="onToggleChange('minimizeToTray', !app.settings.minimizeToTray)"
          >
            <span
              ><strong>关闭时收起到托盘</strong
              ><small id="desc-set-minimize">{{
                app.settings.trayEnabled
                  ? "关闭窗口会隐藏到托盘；彻底退出请使用托盘菜单或下方退出按钮。"
                  : "需先开启「启用系统托盘」后才能收起到托盘。"
              }}</small></span
            >
            <ToggleSwitch
              :model-value="app.settings.trayEnabled && app.settings.minimizeToTray"
              :disabled="!app.settings.trayEnabled"
              label="关闭时收起到托盘"
              described-by="desc-set-minimize"
              @update:model-value="onToggleChange('minimizeToTray', $event)"
              @click.stop
            />
          </div>
          <div
            class="switch-row"
            @click="onToggleChange('confirmOnQuit', !app.settings.confirmOnQuit)"
          >
            <span
              ><strong>关闭时确认</strong
              ><small id="desc-set-confirm"
                >未收起到托盘且有连接运行中时，关闭窗口前弹出二次确认。</small
              ></span
            >
            <ToggleSwitch
              :model-value="app.settings.confirmOnQuit"
              label="关闭时确认"
              described-by="desc-set-confirm"
              @update:model-value="onToggleChange('confirmOnQuit', $event)"
              @click.stop
            />
          </div>
          <div
            class="switch-row"
            @click="onToggleChange('notifications', !app.settings.notifications)"
          >
            <span
              ><strong>系统通知</strong
              ><small id="desc-set-notify"
                >连接异常、恢复或发现新版本时发送系统通知。</small
              ></span
            >
            <ToggleSwitch
              :model-value="app.settings.notifications"
              label="系统通知"
              described-by="desc-set-notify"
              @update:model-value="onToggleChange('notifications', $event)"
              @click.stop
            />
          </div>
        </div>
      </section>

      <section id="settings-data" class="panel data-panel">
        <div class="panel-head">
          <div class="row">
            <div class="pref-mark neutral"><Database :size="20" /></div>
            <div>
              <h2 class="section-title">数据与诊断</h2>
              <p class="section-desc">配置、密钥、日志和更新缓存的本地位置。</p>
            </div>
          </div>
        </div>

        <div class="data-path">
          <span class="label">数据目录</span>
          <button class="path-link mono" type="button" @click="app.openDataDir">
            {{ app.appInfo?.dataDir || "..." }}
          </button>
        </div>

        <div class="data-actions">
          <button
            class="btn btn-secondary btn-sm"
            type="button"
            @click="app.openDataDir"
          >
            <Database :size="13" /> 打开数据目录
          </button>
          <button
            class="btn btn-secondary btn-sm"
            type="button"
            @click="app.openUpdateLog"
          >
            <FileText :size="13" /> 更新日志
          </button>
          <button
            class="btn btn-secondary btn-sm"
            type="button"
            @click="loadDiagnostics"
          >
            <Info :size="13" /> 查看诊断信息
          </button>
          <button
            class="btn btn-secondary btn-sm"
            type="button"
            @click="app.openNpcReleasePage"
          >
            <BookOpen :size="13" /> djylb/nps 发布页
          </button>
        </div>

        <div class="about-grid">
          <div class="about-item">
            <span class="label">客户端版本</span>
            <span class="mono">v{{ app.version }}</span>
          </div>
          <div class="about-item">
            <span class="label">构建提交</span>
            <span class="mono">{{ app.appInfo?.commit || "local" }}</span>
          </div>
          <div class="about-item">
            <span class="label">构建时间</span>
            <span class="mono">{{ app.appInfo?.buildDate || "unknown" }}</span>
          </div>
          <div class="about-item">
            <span class="label">运行平台</span>
            <span class="mono"
              >{{ app.appInfo?.os }}/{{ app.appInfo?.arch }}</span
            >
          </div>
          <div class="about-item">
            <span class="label">更新仓库</span>
            <button
              class="mono link-btn"
              type="button"
              @click="app.openReleasePage"
            >
              {{ app.appInfo?.repo || "开发构建，未关联" }}
            </button>
          </div>
          <div class="about-item">
            <span class="label">NPC 核心</span>
            <span class="mono">{{ app.binary?.version || "未配置" }}</span>
          </div>
        </div>

        <p class="license-note">
          NPC GUI 是 npc 的独立桌面前端，不随包分发 GPLv3 的 npc 二进制。npc
          核心来自
          <button
            class="link-btn"
            type="button"
            @click="app.openNpcReleasePage"
          >
            djylb/nps
          </button>
          的官方发布。
        </p>
        <div class="danger-foot">
          <span class="subtle small">彻底退出会停止所有由本应用管理的 npc 进程。</span>
          <button
            class="btn btn-danger btn-sm"
            type="button"
            @click="requestQuit"
          >
            <LogOut :size="13" /> 退出应用
          </button>
        </div>
      </section>
    </div>

    <ModalDialog
      :open="diagnosticsOpen"
      title="诊断信息"
      subtitle="已自动隐藏 vkey、密码等敏感内容。"
      width="660px"
      @close="diagnosticsOpen = false"
    >
      <pre class="diagnostics">{{ diagnostics }}</pre>
      <template #footer>
        <button
          class="btn btn-ghost"
          type="button"
          @click="diagnosticsOpen = false"
        >
          关闭
        </button>
        <button
          class="btn btn-secondary"
          type="button"
          @click="copyDiagnostics"
        >
          <Check v-if="diagnosticsCopied" :size="14" />
          <Copy v-else :size="14" />
          {{ diagnosticsCopied ? "已复制" : "复制" }}
        </button>
      </template>
    </ModalDialog>
  </div>
</template>

<style scoped>
.settings-page {
  max-width: 1180px;
}

.settings-stack {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.settings-controls {
  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
}

.settings-nav {
  position: sticky;
  top: 0;
  z-index: 5;
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 0;
  margin-bottom: 16px;
  background: var(--bg);
  border-bottom: 1.5px solid var(--border-strong);
  overflow-x: auto;
}
.nav-tabs {
  display: flex;
  flex-wrap: nowrap;
  gap: 6px;
  flex: none;
}
.nav-pill {
  border-color: var(--border);
  background: var(--surface);
  color: var(--text-2);
}
.nav-pill.active {
  background: var(--ink);
  border-color: var(--ink);
  color: var(--ink-on);
}
.autosave-status {
  display: inline-flex;
  align-items: center;
  align-self: flex-start;
  gap: 5px;
  padding: 5px 10px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--surface);
  color: var(--text-3);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  flex: none;
}
.autosave-status.is-saved {
  color: var(--ok);
  border-color: var(--ok-border);
  background: var(--ok-soft);
}
.settings-maintenance {
  display: flex;
  flex-direction: column;
  gap: 15px;
  scroll-margin-top: 76px;
}
.settings-nav + .settings-stack > * {
  scroll-margin-top: 76px;
}

.panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.pref-mark {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  flex: none;
  margin-right: 10px;
  border: 1.5px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: var(--accent-soft);
  color: var(--accent);
}

.pref-mark.neutral {
  background: var(--surface-2);
  color: var(--text-2);
}

.preferences,
.data-panel {
  padding: 19px;
}

.pref-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
  margin-top: 18px;
}

.switch-list {
  display: flex;
  flex-direction: column;
  margin-top: 16px;
  border-top: 1px solid var(--border-soft);
}

.switch-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 4px;
  border-bottom: 1px solid var(--border-soft);
  cursor: pointer;
  transition: background var(--speed) var(--ease);
}

.switch-row.disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.switch-row:not(.disabled):hover {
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

.data-path {
  margin-top: 16px;
  padding: 12px 0;
  border-top: 1px solid var(--border-soft);
  border-bottom: 1px solid var(--border-soft);
}

.path-link {
  display: block;
  margin-top: 5px;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--text-2);
  font-size: 12px;
  text-align: left;
  word-break: break-all;
}

.path-link:hover {
  color: var(--accent);
}

.data-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  align-items: center;
  margin-top: 14px;
}

.about-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px 20px;
  margin-top: 16px;
  padding: 14px 0;
  border-top: 1px solid var(--border-soft);
  border-bottom: 1px solid var(--border-soft);
}

.about-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.danger-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-top: 14px;
  padding-top: 14px;
  border-top: 1px solid var(--border-soft);
}

.about-item .label {
  color: var(--text-3);
  font-size: 12px;
  font-weight: 500;
}

.about-item .mono {
  color: var(--text-2);
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.link-btn {
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--accent);
  font-size: 12px;
  text-align: left;
}

.link-btn:hover {
  text-decoration: underline;
}

.license-note {
  margin-top: 14px;
  color: var(--text-4);
  font-size: 12px;
  line-height: 1.6;
}

.diagnostics {
  margin: 0;
  padding: 12px;
  max-height: 46vh;
  overflow: auto;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg-soft);
  color: var(--text-2);
  font-family: var(--font-mono);
  font-size: 12px;
  line-height: 1.65;
  white-space: pre-wrap;
  word-break: break-word;
}

@media (max-width: 900px) {
  .pref-grid {
    grid-template-columns: 1fr;
  }

  .about-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
