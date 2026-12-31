<script setup lang="ts">
import { computed } from "vue";
import { ArrowRight, Pencil, RotateCw, TriangleAlert } from "lucide-vue-next";
import { hasActiveProcess, isTransitioning } from "@/lib/connection-filter";
import {
  errorRecoveryHint,
  formatDateTime,
  formatDuration,
  formatTime,
  isErrorLevel,
  levelLabel,
} from "@/lib/format";
import type { LogEntry, Profile, RuntimeInfo } from "@/lib/types";

const props = defineProps<{
  profile: Profile;
  runtime: RuntimeInfo;
  entries: LogEntry[];
  now: number;
  busy: boolean;
}>();

const emit = defineEmits<{
  edit: [];
  restart: [];
  logs: [];
  errorLogs: [];
}>();

const active = computed(() => hasActiveProcess(props.runtime));
const recentLogs = computed(() => props.entries.slice(-5).map(previewEntry));

function previewEntry(entry: LogEntry): LogEntry {
  const prefix =
    /^time=(\d{4}-\d\d-\d\dT\S+) level=(TRACE|DEBUG|INFO|WARN|ERROR|FATAL|PANIC)\s+(?=\S)/i.exec(
      entry.text,
    );
  if (!prefix) return entry;
  const time = Date.parse(prefix[1]);
  if (!Number.isFinite(time)) return entry;
  return {
    ...entry,
    time,
    level: prefix[2].toLowerCase(),
    text: entry.text.slice(prefix[0].length),
  };
}
</script>

<template>
  <div class="connection-details">
    <header class="detail-heading">
      <h2>连接详情</h2>
      <div class="row wrap detail-actions">
        <button
          v-if="active && !runtime.pendingRestart"
          class="btn btn-ghost btn-sm"
          type="button"
          :disabled="busy || isTransitioning(runtime.state)"
          @click="emit('restart')"
        >
          <RotateCw :size="14" aria-hidden="true" /> 重启
        </button>
        <button
          class="btn btn-secondary btn-sm"
          type="button"
          @click="emit('edit')"
        >
          <Pencil :size="13" aria-hidden="true" /> 编辑配置
        </button>
      </div>
    </header>

    <div v-if="runtime.state === 'error'" class="detail-error">
      <TriangleAlert :size="16" aria-hidden="true" />
      <div class="detail-error-copy">
        <strong>连接异常</strong>
        <p v-if="runtime.lastError">{{ runtime.lastError }}</p>
        <p v-if="runtime.lastError">
          {{ errorRecoveryHint(runtime.lastError) }}
        </p>
      </div>
      <button
        class="btn btn-ghost btn-sm"
        type="button"
        @click="emit('errorLogs')"
      >
        查看错误日志 <ArrowRight :size="13" aria-hidden="true" />
      </button>
    </div>

    <div class="detail-facts">
      <dl class="detail-metrics">
        <div>
          <dt>进程 PID</dt>
          <dd>{{ runtime.pid || (active ? "—" : "未运行") }}</dd>
        </div>
        <div>
          <dt>运行时长</dt>
          <dd>{{ active ? formatDuration(runtime.startedAt, now) : "—" }}</dd>
        </div>
        <div>
          <dt>重连次数</dt>
          <dd>{{ runtime.reconnects }} 次</dd>
        </div>
      </dl>
      <dl class="detail-config">
        <div>
          <dt>自动重连</dt>
          <dd>{{ profile.autoReconnection ? "已开启" : "已关闭" }}</dd>
        </div>
        <div>
          <dt>随应用启动</dt>
          <dd>{{ profile.autoStart ? "已开启" : "已关闭" }}</dd>
        </div>
        <div>
          <dt>日志等级</dt>
          <dd>{{ profile.logLevel || "info" }}</dd>
        </div>
      </dl>
    </div>

    <section class="detail-logs">
      <header class="detail-heading">
        <h3>最近日志</h3>
        <button
          class="btn btn-ghost btn-sm"
          type="button"
          @click="emit('logs')"
        >
          查看全部日志 <ArrowRight :size="13" aria-hidden="true" />
        </button>
      </header>
      <ul v-if="recentLogs.length" class="mini-logs mono" role="list">
        <li
          v-for="entry in recentLogs"
          :key="entry.seq"
          class="mini-log-line"
          :class="{
            'is-err': isErrorLevel(entry.level),
            'is-warn': entry.level === 'warn',
          }"
        >
          <span class="mini-log-time" :title="formatDateTime(entry.time)">{{
            formatTime(entry.time)
          }}</span>
          <span class="mini-log-level">{{ levelLabel(entry.level) }}</span>
          <span class="mini-log-message" :title="entry.text">{{
            entry.text
          }}</span>
        </li>
      </ul>
      <p v-else class="detail-empty">暂无日志</p>
    </section>
  </div>
</template>

<style scoped>
.connection-details {
  font-size: 13px;
  overflow-wrap: anywhere;
}
.detail-heading {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 6px 12px;
}
.detail-heading h2 {
  font-size: 14px;
  font-weight: 620;
}
.detail-heading h3 {
  font-size: 13px;
  font-weight: 600;
}
.detail-actions {
  gap: 4px;
}
.detail-facts {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
  padding: 10px 0 16px;
  border-bottom: 1px solid var(--border-soft);
}
.detail-metrics,
.detail-config {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  margin: 0;
}
.detail-metrics {
  border-inline-end: 1px solid var(--border-soft);
  padding-inline-end: 16px;
}
dt {
  color: var(--text-3);
  font-size: 12px;
}
dd {
  margin: 3px 0 0;
  font-weight: 550;
}
.detail-error {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  gap: 8px 10px;
  margin: 8px 0 12px;
  padding: 10px 12px;
  border: 1px solid var(--error-border);
  border-radius: var(--radius-sm);
  color: var(--error);
  background: var(--error-soft);
}
.detail-error > svg {
  flex: none;
  margin-top: 2px;
}
.detail-error-copy {
  flex: 1 1 180px;
  min-width: 0;
}
.detail-error p {
  margin-top: 3px;
  user-select: text;
}
.detail-error button {
  color: inherit;
}
.detail-logs {
  margin-top: 8px;
}
.detail-logs button {
  margin-right: -6px;
}
.detail-empty {
  margin: 6px 0 0;
  color: var(--text-3);
}
.mini-logs {
  margin: 4px 0 0;
  padding: 0 10px;
  list-style: none;
  border: 1px solid var(--border-soft);
  border-radius: var(--radius-sm);
  background: var(--code-bg);
  color: var(--text-2);
  font-size: 12px;
  line-height: 1.6;
  user-select: text;
}
.mini-log-line {
  display: grid;
  grid-template-columns: 8ch 3ch minmax(0, 1fr);
  gap: 10px;
  padding-block: 6px;
}
.mini-log-line + .mini-log-line {
  border-top: 1px solid var(--border-soft);
}
.mini-log-time {
  color: var(--text-3);
}
.mini-log-level {
  font-weight: 600;
}
.mini-log-message {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3;
  overflow: hidden;
}
.is-err .mini-log-level {
  color: var(--error);
}
.is-warn .mini-log-level {
  color: var(--warn);
}
@media (max-width: 900px) {
  .detail-facts {
    grid-template-columns: minmax(0, 1fr);
    gap: 12px;
  }
  .detail-metrics {
    border-inline-end: 0;
    border-bottom: 1px solid var(--border-soft);
    padding: 0 0 12px;
  }
}
@media (max-width: 480px) {
  .mini-log-line {
    grid-template-columns: 8ch 1fr;
    row-gap: 2px;
  }
  .mini-log-message {
    grid-column: 1 / -1;
  }
}
</style>
