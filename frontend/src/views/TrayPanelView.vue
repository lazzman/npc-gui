<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref } from "vue";
import { ExternalLink, RefreshCw, Settings, X } from "lucide-vue-next";
import BrandMark from "@/components/layout/BrandMark.vue";
import ToggleSwitch from "@/components/ui/ToggleSwitch.vue";
import {
  connectionFilters,
  connectionTone,
  isTransitioning,
  matchesConnectionFilter,
  type ConnectionFilter,
} from "@/lib/connection-filter";
import { connTypeLabel, stateLabel } from "@/lib/format";
import { onBackendEvent } from "@/lib/events";
import { watchTheme } from "@/lib/theme";
import type { RunState } from "@/lib/types";

interface TrayProfile {
  ID: string;
  Name: string;
  Protocol: string;
  Host: string;
  State: RunState;
  Active: boolean;
}

interface TraySnapshot {
  Theme: string;
  LaunchAtLogin: boolean;
  Profiles: TrayProfile[] | null;
}

interface TrayUpdate {
  Snapshot: TraySnapshot;
  Reply: boolean;
  Message: string;
}

const bridge = window.go?.main?.TrayPanel;
const snapshot = ref<TraySnapshot>({
  Theme: "system",
  LaunchAtLogin: false,
  Profiles: [],
});
const filter = ref<ConnectionFilter>("all");
const busy = ref("");
const busyProfile = ref("");
const message = ref("");
const confirming = ref(false);
const cancelStop = ref<HTMLButtonElement | null>(null);
const stopButton = ref<HTMLButtonElement | null>(null);
const stopTheme = watchTheme(() => snapshot.value.Theme);
const profiles = computed(() => snapshot.value.Profiles ?? []);
const visible = computed(() =>
  profiles.value.filter((profile) =>
    matchesConnectionFilter(profile.State, filter.value),
  ),
);
const tabs = computed(() =>
  connectionFilters
    .filter(({ key }) => key !== "pending")
    .map(({ key, label }) => ({
      key,
      label: key === "all" ? "全部" : label,
      count: profiles.value.filter((profile) =>
        matchesConnectionFilter(profile.State, key),
      ).length,
    })),
);
const activeCount = computed(
  () => profiles.value.filter((profile) => profile.Active).length,
);
const duplicateNames = computed(() => {
  const seen = new Set<string>();
  const duplicates = new Set<string>();
  for (const profile of profiles.value) {
    if (seen.has(profile.Name)) duplicates.add(profile.Name);
    seen.add(profile.Name);
  }
  return duplicates;
});
const cleanups: (() => void)[] = [];
let shown = false;
let closing = false;

function dismiss() {
  if (shown && !closing) {
    closing = true;
    void bridge?.Close();
  }
}

async function setConfirmation(open: boolean) {
  confirming.value = open;
  await nextTick();
  (open ? cancelStop : stopButton).value?.focus();
}

function selectFilter(key: ConnectionFilter) {
  confirming.value = false;
  filter.value = key;
}

function onKey(event: KeyboardEvent) {
  if (event.key !== "Escape" || event.repeat) return;
  if (confirming.value) void setConfirmation(false);
  else if (message.value) message.value = "";
  else dismiss();
}

async function update(state: TrayUpdate) {
  snapshot.value = state.Snapshot;
  if (state.Reply) {
    busy.value = "";
    busyProfile.value = "";
    message.value = state.Message;
  }
  if (!activeCount.value) confirming.value = false;
  if (!shown && bridge) {
    shown = true;
    await nextTick();
    await bridge.Show();
  }
}

async function send(action: string, id = "") {
  if (busy.value) return;
  confirming.value = false;
  message.value = "";
  busy.value = action;
  busyProfile.value = id;
  try {
    if (bridge) {
      await bridge.Send(action, id);
      if (["open", "inspect", "settings", "quit"].includes(action)) dismiss();
    } else if (import.meta.env.DEV) {
      const { previewTray } = await import("@/lib/tray-preview");
      snapshot.value = await previewTray(action, id);
      busy.value = "";
      busyProfile.value = "";
    }
  } catch {
    message.value = "无法完成操作，请打开主窗口查看。";
    busy.value = "";
    busyProfile.value = "";
  }
}

onMounted(async () => {
  window.addEventListener("keydown", onKey);
  if (bridge) {
    cleanups.push(onBackendEvent<TrayUpdate>("tray:state", update));
    window.addEventListener("blur", dismiss);
    await bridge.Connect();
  } else if (import.meta.env.DEV) {
    const { previewTray } = await import("@/lib/tray-preview");
    cleanups.push(
      onBackendEvent("runtime:state", async () => {
        snapshot.value = await previewTray("refresh");
      }),
    );
    snapshot.value = await previewTray("refresh");
  }
});
onUnmounted(() => {
  stopTheme();
  for (const cleanup of cleanups) cleanup();
  window.removeEventListener("blur", dismiss);
  window.removeEventListener("keydown", onKey);
});
</script>

<template>
  <main class="tray-panel" aria-label="NPC GUI 连接面板">
    <header class="tray-header">
      <div class="tray-brand"><BrandMark :size="20" /> NPC GUI</div>
      <button
        type="button"
        title="刷新状态"
        aria-label="刷新状态"
        :disabled="!!busy"
        @click="send('refresh')"
      >
        <RefreshCw :size="16" :class="{ 'spin-anim': busy === 'refresh' }" />
      </button>
      <button
        type="button"
        title="显示主窗口"
        aria-label="显示主窗口"
        :disabled="!!busy"
        @click="send('open')"
      >
        <ExternalLink :size="16" />
      </button>
      <button
        type="button"
        title="设置"
        aria-label="设置"
        :disabled="!!busy"
        @click="send('settings')"
      >
        <Settings :size="17" />
      </button>
    </header>
    <div class="tray-tabs" role="group" aria-label="按状态筛选连接">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        type="button"
        :aria-pressed="filter === tab.key"
        @click="selectFilter(tab.key)"
      >
        {{ tab.label }} <span>{{ tab.count }}</span>
      </button>
    </div>
    <section class="tray-list" aria-label="连接清单" :aria-busy="!!busy">
      <div class="tray-rows">
        <div v-for="profile in visible" :key="profile.ID" class="tray-row">
          <button
            class="tray-name"
            type="button"
            :title="profile.Name + ' · ' + profile.Host + '（查看详情）'"
            :disabled="!!busy"
            @click="send('inspect', profile.ID)"
          >
            <span
              v-if="busyProfile === profile.ID"
              class="spinner"
              aria-hidden="true"
            />
            <span
              v-else
              class="dot"
              :class="connectionTone(profile.State)"
              aria-hidden="true"
            />
            <span class="ellipsis"
              >{{ profile.Name
              }}<span v-if="duplicateNames.has(profile.Name) && profile.Host">
                · {{ profile.Host }}</span
              ></span
            >
          </button>
          <span class="tray-state"
            >{{ connTypeLabel(profile.Protocol) }} ·
            {{ stateLabel(profile.State) }}</span
          >
          <ToggleSwitch
            :model-value="profile.Active"
            :label="
              profile.Name +
              (duplicateNames.has(profile.Name) && profile.Host
                ? ' · ' + profile.Host
                : '') +
              '运行开关'
            "
            :disabled="!!busy || isTransitioning(profile.State)"
            @update:model-value="send($event ? 'start' : 'stop', profile.ID)"
          />
        </div>
        <div v-if="!visible.length" class="tray-empty" role="status">
          <button v-if="!profiles.length" type="button" @click="send('open')">
            打开主窗口添加连接
          </button>
          <span v-else>当前筛选下没有连接</span>
        </div>
      </div>
      <div v-if="message" role="alert" class="tray-bulk tray-error">
        <span tabindex="0">{{ message }}</span>
        <button type="button" aria-label="关闭提示" @click="message = ''">
          <X :size="14" aria-hidden="true" />
        </button>
      </div>
      <div v-else-if="confirming" class="tray-bulk">
        <button type="button" class="confirm-stop" @click="send('stopAll')">
          确认停止 {{ activeCount }} 个连接
        </button>
        <button ref="cancelStop" type="button" @click="setConfirmation(false)">
          取消
        </button>
      </div>
      <div v-else class="tray-bulk">
        <button
          type="button"
          title="启动所有未运行的连接，不受筛选影响"
          :disabled="!!busy || activeCount === profiles.length"
          @click="send('startAll')"
        >
          <span v-if="busy === 'startAll'" class="spinner" aria-hidden="true" />
          全部启动
        </button>
        <button
          ref="stopButton"
          type="button"
          title="停止所有运行中的连接，不受筛选影响"
          :disabled="!!busy || !activeCount"
          @click="setConfirmation(true)"
        >
          <span v-if="busy === 'stopAll'" class="spinner" aria-hidden="true" />
          全部停止
        </button>
      </div>
    </section>
    <footer class="tray-footer">
      <span class="row"
        >开机自启
        <ToggleSwitch
          :model-value="snapshot.LaunchAtLogin"
          :disabled="!!busy"
          label="开机自启"
          @update:model-value="send($event ? 'enableLogin' : 'disableLogin')"
      /></span>
      <button
        type="button"
        title="停止全部连接并退出 NPC GUI"
        :disabled="!!busy"
        @click="send('quit')"
      >
        退出
      </button>
    </footer>
  </main>
</template>

<style scoped>
.tray-panel {
  height: 100vh;
  max-height: 496px;
  max-width: 428px;
  margin: auto;
  display: flex;
  flex-direction: column;
  padding: 0 12px;
  background: var(--bg);
  color: var(--text);
  font-size: 13px;
}
.tray-header,
.tray-brand,
.tray-tabs,
.tray-row,
.tray-name,
.tray-bulk,
.tray-footer,
.tray-error {
  display: flex;
  align-items: center;
  gap: 8px;
}
.tray-header {
  flex: none;
  height: 48px;
  padding-inline: 4px 0;
  gap: 3px;
}
.tray-brand {
  font-weight: 650;
  margin-right: auto;
  font-size: 15px;
}
button:where(:not(.switch)) {
  background: transparent;
  border: 0;
  padding: 5px;
  border-radius: 6px;
  color: var(--text-2);
}
button:where(:not(.switch)):enabled:hover {
  background: var(--surface-3);
  color: var(--text);
}
button:where(:not(.switch)):disabled {
  cursor: not-allowed;
  opacity: 0.55;
}
.tray-header button {
  display: inline-grid;
  place-items: center;
  width: 30px;
  height: 30px;
}
.tray-tabs {
  flex: none;
  height: 30px;
  margin-bottom: 10px;
  gap: 3px;
}
.tray-tabs button {
  height: 100%;
  flex: 1;
  padding: 0;
  white-space: nowrap;
  border: 1px solid transparent;
  border-radius: 8px;
}
.tray-tabs button[aria-pressed="true"] {
  background: var(--surface);
  border-color: var(--border);
  color: var(--text);
  font-weight: 600;
}
.tray-tabs span,
.tray-state,
.tray-empty {
  color: var(--text-3);
}
.tray-list {
  display: flex;
  flex-direction: column;
  min-height: 0;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 11px;
  overflow: hidden;
}
.tray-rows {
  overflow: auto;
}
.tray-row {
  gap: 12px;
  height: 44px;
  padding: 0 14px;
  border-bottom: 1px solid var(--border-soft);
}
.tray-row:last-child {
  border-bottom: 0;
}
.tray-row:hover {
  background: var(--surface-hover);
}
.tray-name {
  flex: 1;
  min-width: 0;
  height: 100%;
  text-align: left;
  padding: 0;
  font-weight: 550;
  color: var(--text);
}
.tray-name .ellipsis {
  min-width: 0;
}
.tray-name:enabled:hover {
  background: none;
  text-decoration: underline;
}
.tray-name:focus-visible {
  outline-offset: -2px;
}
.tray-name .dot {
  width: 7px;
  height: 7px;
}
.tray-name .spinner {
  flex: none;
  width: 11px;
  height: 11px;
}
.tray-state {
  font-size: 12px;
  white-space: nowrap;
}
.tray-panel :deep(.switch) {
  width: 32px;
  height: 20px;
}
.tray-panel :deep(.switch-thumb) {
  width: 14px;
  height: 14px;
}
.tray-panel :deep(.switch.on .switch-thumb) {
  transform: translateX(12px);
}
.tray-empty {
  display: grid;
  place-items: center;
  text-align: center;
  min-height: 44px;
}
.tray-bulk {
  flex: none;
  height: 40px;
  padding-inline: 9px;
  justify-content: space-between;
  border-top: 1px solid var(--border-soft);
}
.tray-bulk button {
  display: inline-flex;
  gap: 6px;
  align-items: center;
}
.tray-footer {
  flex: none;
  justify-content: space-between;
  margin: auto -12px 0;
  padding: 0 11px 0 16px;
  height: 46px;
  border-top: 1px solid var(--border);
  color: var(--text-2);
}
.tray-error,
.tray-bulk .confirm-stop,
.tray-bulk .confirm-stop:enabled:hover {
  color: var(--error);
}
.tray-bulk .confirm-stop {
  background: var(--error-soft);
}
.tray-error {
  padding-left: 14px;
  background: var(--error-soft);
  border-color: var(--error-border);
}
.tray-error span {
  max-height: 34px;
  min-width: 0;
  font-size: 12px;
  line-height: 17px;
  outline-offset: -2px;
  overflow: auto;
  overflow-wrap: anywhere;
}
.tray-error button {
  display: inline-grid;
  place-items: center;
  flex: none;
}
@media (max-width: 360px) {
  .tray-tabs {
    font-size: 12px;
  }
  .tray-row {
    gap: 6px;
    padding: 0 8px;
  }
}
</style>
