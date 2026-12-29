<script setup lang="ts">
import { computed } from "vue";
import {
  Play,
  RotateCw,
  Square,
  TerminalSquare,
  TriangleAlert,
} from "lucide-vue-next";
import type { LogEntry, Profile, RuntimeInfo } from "@/lib/types";
import {
  connTypeLabel,
  errorRecoveryHint,
  formatDuration,
  isAlertLevel,
  isErrorLevel,
  levelLabel,
  relativeTime,
} from "@/lib/format";
import StatusBadge from "@/components/ui/StatusBadge.vue";

const props = withDefaults(
  defineProps<{
    profile: Profile;
    runtime: RuntimeInfo;
    lastLog?: LogEntry;
    now: number;
    selected?: boolean;
    busy?: boolean;
  }>(),
  { selected: false, busy: false },
);

const emit = defineEmits<{
  select: [];
  start: [];
  stop: [];
  restart: [];
  logs: [];
  errorLogs: [];
  edit: [];
}>();

const active = computed(() =>
  ["starting", "running", "online", "reconnecting", "stopping"].includes(
    props.runtime.state,
  ),
);
const uptime = computed(() =>
  formatDuration(props.runtime.startedAt, props.now),
);
const hasRuntimeError = computed(
  () => props.runtime.state === "error" && Boolean(props.runtime.lastError),
);
const lastText = computed(
  () =>
    (hasRuntimeError.value ? props.runtime.lastError : props.lastLog?.text) ||
    "等待启动后输出日志",
);
const lastLevel = computed(() =>
  hasRuntimeError.value ? "error" : props.lastLog?.level || "info",
);
const recoveryHint = computed(() =>
  hasRuntimeError.value ? errorRecoveryHint(props.runtime.lastError) : "",
);
const statusClass = computed(() => {
  switch (props.runtime.state) {
    case "online":
      return "online";
    case "starting":
    case "running":
    case "reconnecting":
      return "pending";
    case "error":
      return "error";
    case "stopping":
      return "stopping";
    default:
      return "idle";
  }
});
const protoKey = computed(() => (props.profile.connType || "auto").toLowerCase());
const metaLine = computed(() => {
  if (active.value) {
    const parts = [];
    if (props.runtime.pid) parts.push("PID " + props.runtime.pid);
    parts.push("稳定运行 " + uptime.value);
    if (props.runtime.reconnects > 0) parts.push("重连 " + props.runtime.reconnects);
    return parts.join(" · ");
  }
  if (hasRuntimeError.value) {
    return props.runtime.lastLogAt
      ? "异常中断 · " + relativeTime(props.runtime.lastLogAt, props.now)
      : "连接异常 · 需排查";
  }
  return props.profile.autoStart ? "已停止 · 随应用自动启动" : "手动待命";
});
</script>

<template>
  <article
    class="route-row"
    :class="[
      'is-' + statusClass,
      { 'is-selected': selected, 'has-error': hasRuntimeError },
    ]"
    @click="emit('select')"
    @dblclick="emit('edit')"
  >
    <div class="row-main">
      <div class="row-ring-col">
        <span class="status-ring" :class="'is-' + statusClass" aria-hidden="true" />
      </div>

      <div class="row-identity">
        <div class="name-line">
          <button
            class="title-btn ellipsis"
            type="button"
            :aria-pressed="selected"
            :title="(profile.name || '未命名连接') + '（点击查看详情，双击编辑）'"
            @click.stop="emit('select')"
            @dblclick.stop="emit('edit')"
          >
            {{ profile.name || "未命名连接" }}
          </button>
          <span
            v-if="active && runtime.pendingRestart"
            class="badge badge-warn restart-badge"
          >
            <TriangleAlert :size="11" /> 待重启
          </span>
          <span
            v-if="profile.autoStart"
            class="auto-chip"
            title="随应用自动启动"
          >自启</span>
        </div>
        <div class="meta-line mono ellipsis" :title="metaLine">{{ metaLine }}</div>
      </div>

      <div class="row-route mono" :title="profile.server">
        <span class="proto-chip">
          <i class="proto-bar" :class="'proto-' + protoKey" aria-hidden="true" />
          {{ connTypeLabel(profile.connType) }}
        </span>
        <span class="route-dash" aria-hidden="true">──▶</span>
        <span class="route-target ellipsis">{{ profile.server }}</span>
      </div>

      <div class="row-state">
        <StatusBadge :state="runtime.state" :show-dot="false" compact />
      </div>

      <div class="row-actions" @click.stop>
        <button
          class="mini-btn"
          type="button"
          title="查看日志"
          @click="emit('logs')"
        >
          <TerminalSquare :size="13" aria-hidden="true" />
          <span>日志</span>
        </button>
        <button
          v-if="active && runtime.pendingRestart"
          class="mini-btn is-restart"
          type="button"
          :disabled="busy"
          title="配置已变更，重启以应用新配置"
          @click="emit('restart')"
        >
          <span v-if="busy" class="spinner" />
          <RotateCw v-else :size="12" aria-hidden="true" />
          <span>{{ busy ? "重启中" : "重启" }}</span>
        </button>
        <button
          v-if="!active"
          class="mini-btn is-start"
          type="button"
          :disabled="busy"
          @click="emit('start')"
        >
          <span v-if="busy" class="spinner" />
          <Play v-else :size="12" fill="currentColor" aria-hidden="true" />
          <span>{{ busy ? "启动中" : "启动" }}</span>
        </button>
        <button
          v-else
          class="mini-btn is-stop"
          type="button"
          :disabled="busy"
          @click="emit('stop')"
        >
          <span v-if="busy" class="spinner" />
          <Square v-else :size="11" fill="currentColor" aria-hidden="true" />
          <span>{{ busy ? "停止中" : "停止" }}</span>
        </button>
      </div>
    </div>

    <div v-if="hasRuntimeError" class="row-diagnostic" @click.stop>
      <div class="diag-msg">
        <TriangleAlert :size="14" class="diag-icon" aria-hidden="true" />
        <span class="diag-level mono">{{ levelLabel(lastLevel) }}</span>
        <span class="diag-text ellipsis" :title="lastText">{{ lastText }}</span>
      </div>
      <div class="diag-foot">
        <span class="diag-hint">{{ recoveryHint }}</span>
        <button
          class="diag-link"
          type="button"
          @click="emit('errorLogs')"
        >
          查看错误日志
        </button>
      </div>
    </div>

    <div
      v-else-if="isAlertLevel(lastLevel) && props.lastLog"
      class="row-warn-note mono"
      :class="{ 'is-error': isErrorLevel(lastLevel) }"
    >
      <span class="diag-level">{{ levelLabel(lastLevel) }}</span>
      <span class="ellipsis" :title="lastText">{{ lastText }}</span>
    </div>
  </article>
</template>

<style scoped>
.route-row {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 15px 18px;
  border: 0;
  border-bottom: 1.5px solid var(--border);
  border-radius: 0;
  background: var(--surface);
  color: var(--text);
  cursor: pointer;
  transition:
    background var(--speed) var(--ease),
    border-color var(--speed) var(--ease),
    color var(--speed) var(--ease);
}

.route-row:last-child {
  border-bottom: 0;
}

.route-row:hover {
  background: var(--surface-hover);
}

.route-row.has-error {
  background: var(--error-soft);
}

.route-row.is-selected {
  background: var(--selected-bg);
  color: var(--selected-text);
}

[data-theme="dark"] .route-row.is-selected {
  background: var(--selected-bg);
  color: var(--selected-text);
  outline: 1.5px solid var(--selected-border);
  outline-offset: -1.5px;
}

[data-theme="light"] .route-row.is-selected .status-ring.is-online {
  border-color: #4ef0aa;
}
[data-theme="light"] .route-row.is-selected .status-ring.is-online::after {
  background: #4ef0aa;
}
[data-theme="light"] .route-row.is-selected .status-ring.is-error {
  border-color: #ff9c87;
}
[data-theme="light"] .route-row.is-selected .status-ring.is-error::after {
  background: #ff9c87;
}
[data-theme="light"] .route-row.is-selected .status-ring.is-pending {
  border-color: #ffd15c;
}
[data-theme="light"] .route-row.is-selected .status-ring.is-pending::after {
  background: #ffd15c;
}
[data-theme="light"] .route-row.is-selected .status-ring.is-stopping {
  border-color: #8ec5ff;
}
[data-theme="light"] .route-row.is-selected .status-ring.is-stopping::after {
  background: #8ec5ff;
}
[data-theme="light"] .route-row.is-selected .status-ring.is-idle {
  border-color: #cfc8bc;
}
[data-theme="light"] .route-row.is-selected .proto-bar.proto-tls {
  background: #4ef0aa;
}
[data-theme="light"] .route-row.is-selected .proto-bar.proto-quic {
  background: #8ec5ff;
}
[data-theme="light"] .route-row.is-selected .proto-bar.proto-wss,
[data-theme="light"] .route-row.is-selected .proto-bar.proto-ws {
  background: #ff8873;
}
[data-theme="light"] .route-row.is-selected .proto-bar.proto-kcp {
  background: #ffd15c;
}
[data-theme="light"] .route-row.is-selected .proto-bar.proto-auto,
[data-theme="light"] .route-row.is-selected .proto-bar.proto-tcp {
  background: #ffffff;
}

.row-main {
  display: grid;
  grid-template-columns: 22px minmax(150px, 1.05fr) minmax(180px, 1.35fr) auto auto;
  align-items: center;
  gap: 14px;
}

.row-ring-col {
  display: flex;
  align-items: center;
  justify-content: center;
}

.row-identity {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.name-line {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}

.title-btn {
  padding: 0;
  border: 0;
  background: transparent;
  color: inherit;
  font-size: 14.5px;
  font-weight: 800;
  letter-spacing: -0.01em;
  text-align: left;
  min-width: 0;
}

.title-btn:hover {
  text-decoration: underline;
  text-underline-offset: 3px;
}

.title-btn:focus-visible {
  outline: 2px solid var(--saffron);
  outline-offset: 3px;
  border-radius: 2px;
}

.meta-line {
  font-size: 12px;
  color: var(--text-3);
}

.route-row.is-selected .meta-line {
  color: var(--selected-muted);
}

.auto-chip {
  flex: none;
  padding: 1px 6px;
  border: 1px solid var(--border);
  border-radius: 2px;
  font-size: 11px;
  font-weight: 700;
  color: var(--text-2);
}

.route-row.is-selected .auto-chip {
  border-color: rgb(255 255 255 / 28%);
  color: var(--selected-accent);
}

.row-route {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
  font-size: 12px;
}

.route-dash {
  flex: none;
  color: var(--text-4);
  font-size: 11px;
}

.route-row.is-selected .route-dash {
  color: var(--selected-muted);
}

.proto-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  flex: none;
  padding: 2px 7px;
  border: 1px solid var(--border-strong);
  border-radius: 2px;
  background: var(--bg-soft);
  color: var(--text);
  font-size: 11px;
  font-weight: 700;
}

.route-row.is-selected .proto-chip {
  border-color: rgb(255 255 255 / 32%);
  background: rgb(255 255 255 / 10%);
  color: var(--selected-text);
}

[data-theme="dark"] .route-row.is-selected .proto-chip {
  border-color: var(--border-strong);
  background: var(--bg-soft);
  color: var(--text);
}

.route-target {
  min-width: 0;
  font-weight: 600;
}

.row-state {
  flex: none;
}

.route-row.is-selected :deep(.status) {
  background: transparent;
}

[data-theme="light"] .route-row.is-selected :deep(.status-ok) {
  color: #4ef0aa;
  border-color: #4ef0aa;
}

[data-theme="light"] .route-row.is-selected :deep(.status-error) {
  color: #ff9c87;
  border-color: #ff9c87;
}

[data-theme="light"] .route-row.is-selected :deep(.status-warn) {
  color: #ffd15c;
  border-color: #ffd15c;
}

[data-theme="light"] .route-row.is-selected :deep(.status-info) {
  color: #8ec5ff;
  border-color: #8ec5ff;
}

[data-theme="light"] .route-row.is-selected :deep(.status-muted) {
  color: #d6d0c4;
  border-color: rgb(255 255 255 / 36%);
}

.row-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 6px;
}

.mini-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  min-height: 30px;
  padding: 0 11px;
  border: 1.5px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: transparent;
  color: inherit;
  font-size: 12px;
  font-weight: 700;
  white-space: nowrap;
  transition:
    background var(--speed) var(--ease),
    border-color var(--speed) var(--ease);
}

.mini-btn:hover:not(:disabled) {
  background: var(--surface-3);
}

.mini-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.mini-btn.is-start {
  background: var(--ink);
  border-color: var(--ink);
  color: var(--ink-on);
}

.mini-btn.is-start:hover:not(:disabled) {
  opacity: 0.88;
}

.mini-btn.is-restart {
  border-color: var(--warn-border);
  background: var(--warn-soft);
  color: var(--warn);
}

.mini-btn.is-restart:hover:not(:disabled) {
  border-color: var(--warn);
  background: var(--warn-soft);
}

[data-theme="light"] .route-row.is-selected .mini-btn.is-start {
  background: #ffffff;
  border-color: #ffffff;
  color: #171614;
}

[data-theme="light"] .route-row.is-selected .mini-btn:not(.is-start) {
  border-color: rgb(255 255 255 / 44%);
  color: #ffffff;
}

[data-theme="light"] .route-row.is-selected .mini-btn:not(.is-start):hover:not(:disabled) {
  background: rgb(255 255 255 / 14%);
}

[data-theme="light"] .route-row.is-selected .mini-btn.is-restart {
  border-color: #ffd15c;
  background: rgb(255 209 92 / 14%);
  color: #ffd15c;
}

.row-diagnostic {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 9px 0 0;
  border-top: 1px solid var(--error-border);
  color: var(--text);
}

.diag-msg {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
  color: var(--error);
  font-family: var(--font-mono);
  font-size: 12px;
}

.diag-icon,
.diag-level {
  flex: none;
  font-weight: 700;
}

.diag-text {
  min-width: 0;
  flex: 1;
}

.diag-foot {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
  font-size: 12px;
}

.diag-hint {
  color: var(--text-2);
  min-width: 0;
  flex: 1;
}

.diag-link {
  flex: none;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--error);
  font-size: 12px;
  font-weight: 700;
}

.diag-link:hover {
  text-decoration: underline;
}

.row-warn-note {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 0 0;
  border-top: 1px solid var(--warn-border);
  color: var(--warn);
  font-size: 12px;
}

[data-theme="light"] .route-row.is-selected .row-diagnostic {
  border-top-color: rgb(255 156 135 / 42%);
}

[data-theme="light"] .route-row.is-selected .diag-msg,
[data-theme="light"] .route-row.is-selected .diag-link {
  color: #ff9c87;
}

[data-theme="light"] .route-row.is-selected .diag-hint {
  color: #e6dfd4;
}

[data-theme="light"] .route-row.is-selected .row-warn-note {
  border-top-color: rgb(255 209 92 / 42%);
  color: #ffd15c;
}

.restart-badge {
  height: 19px;
  font-size: 11px;
  padding: 0 6px;
}

@media (max-width: 960px) {
  .row-main {
    grid-template-columns: 20px minmax(0, 1fr) auto;
    row-gap: 10px;
  }

  .row-route {
    grid-column: 2 / -1;
  }

  .row-state {
    grid-column: 3;
    grid-row: 1;
  }

  .row-actions {
    grid-column: 2 / -1;
    justify-content: flex-start;
    flex-wrap: wrap;
  }
}

@media (max-width: 560px) {
  .mini-btn {
    min-height: 40px;
    padding: 0 14px;
    font-size: 13px;
  }

  .row-route {
    flex-wrap: wrap;
    row-gap: 4px;
  }

  .diag-foot {
    flex-direction: column;
    align-items: flex-start;
    gap: 6px;
  }

  .diag-link {
    min-height: 36px;
    display: inline-flex;
    align-items: center;
  }
}
</style>
