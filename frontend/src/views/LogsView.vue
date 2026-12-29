<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ArrowDownToLine,
  ChevronDown,
  ChevronUp,
  CircleAlert,
  Eraser,
  Filter,
  Pencil,
  RotateCw,
  Search,
  TerminalSquare,
  TriangleAlert,
  WrapText,
  X,
} from "lucide-vue-next";
import type { LogEntry } from "@/lib/types";
import {
  activeState,
  errorRecoveryHint,
  isErrorLevel,
  levelRank,
  stateLabel,
} from "@/lib/format";
import { compileLogQuery, entryMatchesQuery } from "@/lib/log-search";
import { backend, errorMessage } from "@/lib/backend";
import { useAppStore } from "@/stores/app";
import { useProfilesStore } from "@/stores/profiles";
import { useRuntimesStore } from "@/stores/runtimes";
import { useLogsStore } from "@/stores/logs";
import LogConsole from "@/components/logs/LogConsole.vue";
import SegmentedControl from "@/components/ui/SegmentedControl.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";

const app = useAppStore();
const profiles = useProfilesStore();
const runtimes = useRuntimesStore();
const logs = useLogsStore();
const route = useRoute();
const router = useRouter();

const selected = ref<string>("all");
const minLevel = ref<string>("debug");
const search = ref("");
const caseSensitive = ref(false);
const useRegex = ref(false);
const filterMatchesOnly = ref(false);
const follow = ref(true);
const wrap = ref(true);
const loading = ref(false);
const clearing = ref(false);
const matchCursor = ref(-1);
const errorCursor = ref(-1);
const focusedRow = ref(-1);
const consoleView = ref<InstanceType<typeof LogConsole> | null>(null);
const searchInput = ref<HTMLInputElement | null>(null);
let historyRevision = 0;

const levelOptions = [
  { value: "debug", label: "全部" },
  { value: "info", label: "信息+" },
  { value: "warn", label: "警告+" },
  { value: "error", label: "错误" },
];

const selectedName = computed(() => {
  if (selected.value === "all") return "全部连接";
  return (
    profiles.items.find((p) => p.id === selected.value)?.name || "未知连接"
  );
});

const currentRuntime = computed(() => {
  if (selected.value === "all") return null;
  return runtimes.get(selected.value);
});

const currentState = computed(() => currentRuntime.value?.state ?? null);

const recoveryHint = computed(() => {
  if (currentRuntime.value?.state !== "error" || !currentRuntime.value.lastError)
    return "";
  return errorRecoveryHint(currentRuntime.value.lastError);
});

const sourceEntries = computed<LogEntry[]>(() => {
  if (selected.value === "all") return logs.all;
  return logs.get(selected.value);
});

const total = computed(() => sourceEntries.value.length);

const levelFiltered = computed<LogEntry[]>(() => {
  const threshold = levelRank(minLevel.value);
  if (threshold <= 1) return sourceEntries.value;
  return sourceEntries.value.filter(
    (entry) => levelRank(entry.level) >= threshold,
  );
});

const compiledQuery = computed(() =>
  compileLogQuery(search.value, {
    regex: useRegex.value,
    caseSensitive: caseSensitive.value,
  }),
);

const displayed = computed<LogEntry[]>(() => {
  const q = compiledQuery.value;
  if (filterMatchesOnly.value && q.active && q.valid) {
    return levelFiltered.value.filter((entry) => entryMatchesQuery(entry, q));
  }
  return levelFiltered.value;
});

const matchIndices = computed<number[]>(() => {
  const q = compiledQuery.value;
  if (!q.active || !q.valid) return [];
  const list = displayed.value;
  if (filterMatchesOnly.value) {
    const all = new Array<number>(list.length);
    for (let i = 0; i < list.length; i++) all[i] = i;
    return all;
  }
  const indices: number[] = [];
  for (let i = 0; i < list.length; i++) {
    if (entryMatchesQuery(list[i], q)) indices.push(i);
  }
  return indices;
});

const matchSet = computed(() => {
  const set = new Set<number>();
  for (const idx of matchIndices.value) set.add(idx);
  return set;
});

const errorIndices = computed<number[]>(() => {
  const list = displayed.value;
  const out: number[] = [];
  for (let i = 0; i < list.length; i++) {
    if (isErrorLevel(list[i].level)) out.push(i);
  }
  return out;
});

const activeMatchRow = computed(() => {
  const idx = matchCursor.value;
  if (idx < 0 || idx >= matchIndices.value.length) return -1;
  return matchIndices.value[idx];
});

const activeErrorRow = computed(() => {
  const idx = errorCursor.value;
  if (idx < 0 || idx >= errorIndices.value.length) return -1;
  return errorIndices.value[idx];
});

const matchCounterText = computed(() => {
  if (!compiledQuery.value.active) return "";
  if (!compiledQuery.value.valid) return "语法错";
  const count = matchIndices.value.length;
  if (count === 0) return "0 命中";
  if (matchCursor.value >= 0 && matchCursor.value < count) {
    return `${matchCursor.value + 1} / ${count}`;
  }
  return `${count} 命中`;
});

const errorButtonLabel = computed(() => {
  const count = errorIndices.value.length;
  if (count === 0) return "";
  if (errorCursor.value >= 0 && errorCursor.value < count) {
    return `错误 ${errorCursor.value + 1}/${count}`;
  }
  return `下条错误 (${count})`;
});

const emptyText = computed(() => {
  if (loading.value) return "正在读取日志…";
  if (total.value) return "没有匹配的日志，请调整日志等级或搜索内容。";
  return selected.value === "all"
    ? "还没有任何连接输出日志。"
    : "该连接还没有日志。启动后 npc 的输出会实时显示。";
});

function profileName(id?: string): string {
  if (!id) return "系统";
  return profiles.items.find((p) => p.id === id)?.name || id.slice(0, 6);
}

async function loadHistory(id: string): Promise<void> {
  const revision = ++historyRevision;
  loading.value = id !== "all";
  if (!loading.value) return;
  try {
    const page = await backend.getLogs(id, 0, logs.maxLines);
    if (revision === historyRevision) logs.addPage(page);
  } catch (err) {
    if (revision === historyRevision)
      app.toast("error", "读取日志失败", errorMessage(err));
  } finally {
    if (revision === historyRevision) loading.value = false;
  }
}

function selectProfile(id: string): void {
  selected.value = id;
  follow.value = true;
  matchCursor.value = -1;
  errorCursor.value = -1;
  focusedRow.value = -1;
  void loadHistory(id);
}

async function clear(): Promise<void> {
  if (clearing.value) return;
  const id = selected.value;
  if (id === "all") {
    app.toast("warn", "请选择具体连接后再清空日志");
    return;
  }
  clearing.value = true;
  try {
    const result = await backend.clearLogs(id);
    if (!result.ok) {
      app.toast("error", "清空失败", result.message);
      return;
    }
    if (selected.value === id) {
      historyRevision++;
      loading.value = false;
    }
    logs.clear(id);
    matchCursor.value = -1;
    errorCursor.value = -1;
    focusedRow.value = -1;
    app.toast("success", "已清空界面日志缓冲", "不会删除已写入磁盘的日志文件");
  } catch (err) {
    app.toast("error", "清空失败", errorMessage(err));
  } finally {
    clearing.value = false;
  }
}

async function exportLogs(): Promise<void> {
  if (selected.value === "all") {
    app.toast("warn", "请选择具体连接后再导出日志");
    return;
  }
  try {
    const result = await backend.exportLogs(selected.value);
    if (result.result.ok) app.toast("success", "日志已导出", result.value);
    else app.toast("info", "导出", result.result.message);
  } catch (err) {
    app.toast("error", "导出失败", errorMessage(err));
  }
}

function toggleFollow(): void {
  if (follow.value) {
    follow.value = false;
    return;
  }
  follow.value = true;
  matchCursor.value = -1;
  errorCursor.value = -1;
  focusedRow.value = -1;
  consoleView.value?.scrollToBottom();
}

function stepMatch(direction: 1 | -1): void {
  const count = matchIndices.value.length;
  if (!count) return;
  errorCursor.value = -1;
  focusedRow.value = -1;
  let next: number;
  if (matchCursor.value < 0 || matchCursor.value >= count) {
    next = direction === 1 ? 0 : count - 1;
  } else {
    next = (matchCursor.value + direction + count) % count;
  }
  matchCursor.value = next;
  const rowIndex = matchIndices.value[next];
  follow.value = false;
  void consoleView.value?.scrollToIndex(rowIndex, "center");
}

function stepError(direction: 1 | -1 = 1): void {
  const count = errorIndices.value.length;
  if (!count) return;
  matchCursor.value = -1;
  focusedRow.value = -1;
  let next: number;
  if (errorCursor.value < 0 || errorCursor.value >= count) {
    // When following live tail, jump directly to the most recent error first
    next = follow.value || direction === -1 ? count - 1 : 0;
  } else {
    next = (errorCursor.value + direction + count) % count;
  }
  errorCursor.value = next;
  const rowIndex = errorIndices.value[next];
  follow.value = false;
  void consoleView.value?.scrollToIndex(rowIndex, "center");
}

function onRadarRowJump(rowIndex: number): void {
  focusedRow.value = rowIndex;
  const mIdx = matchIndices.value.indexOf(rowIndex);
  if (mIdx >= 0) {
    matchCursor.value = mIdx;
    errorCursor.value = -1;
    return;
  }
  const eIdx = errorIndices.value.indexOf(rowIndex);
  if (eIdx >= 0) {
    errorCursor.value = eIdx;
    matchCursor.value = -1;
    return;
  }
  matchCursor.value = -1;
  errorCursor.value = -1;
}

function onSearchKeydown(event: KeyboardEvent): void {
  if (event.key === "Escape") {
    if (search.value) {
      event.preventDefault();
      search.value = "";
    }
    return;
  }
  if (event.key === "Enter") {
    event.preventDefault();
    // IME-safe: never step matches while confirming composition candidates (incl. Safari keyCode 229)
    if (event.isComposing || event.keyCode === 229) return;
    stepMatch(event.shiftKey ? -1 : 1);
  }
}

function editSelectedProfile(): void {
  if (selected.value === "all") return;
  profiles.select(selected.value);
  void router.push({ name: "profiles", query: { id: selected.value } });
}

const selectedBusy = computed(
  () => selected.value !== "all" && runtimes.isBusy(selected.value),
);

async function restartSelectedProfile(): Promise<void> {
  const id = selected.value;
  if (id === "all" || runtimes.isBusy(id)) return;
  const name = selectedName.value;
  runtimes.setBusy(id, true);
  try {
    const result = await backend.restartProfile(id);
    if (!result.ok) app.toast("error", "重启失败", result.message);
    else app.toast("success", "已重新启动", name);
  } catch (err) {
    app.toast("error", "重启失败", errorMessage(err));
  } finally {
    runtimes.setBusy(id, false);
  }
}

function onKeydown(event: KeyboardEvent): void {
  if (document.querySelector('[role="dialog"][aria-modal="true"]')) return;
  const target = event.target as HTMLElement | null;
  if (event.key === "Escape" && target === searchInput.value && search.value) {
    search.value = "";
    return;
  }
  if (event.key === "F3") {
    if (matchIndices.value.length) {
      event.preventDefault();
      stepMatch(event.shiftKey ? -1 : 1);
    }
    return;
  }
  const typing = Boolean(
    target &&
      (target.tagName === "INPUT" ||
        target.tagName === "TEXTAREA" ||
        target.tagName === "SELECT" ||
        target.isContentEditable),
  );
  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "f") {
    event.preventDefault();
    searchInput.value?.focus();
    searchInput.value?.select();
    return;
  }
  if (!typing && event.key === "/") {
    event.preventDefault();
    searchInput.value?.focus();
    return;
  }
  if (
    !typing &&
    !event.metaKey &&
    !event.ctrlKey &&
    !event.altKey &&
    event.key.toLowerCase() === "e" &&
    errorIndices.value.length > 0
  ) {
    event.preventDefault();
    stepError(event.shiftKey ? -1 : 1);
  }
}

watch([search, useRegex, caseSensitive, filterMatchesOnly, minLevel], () => {
  matchCursor.value = -1;
  errorCursor.value = -1;
  focusedRow.value = -1;
});

watch(matchIndices, (list) => {
  if (matchCursor.value >= list.length) {
    matchCursor.value = list.length ? list.length - 1 : -1;
  }
});

watch(errorIndices, (list) => {
  if (errorCursor.value >= list.length) {
    errorCursor.value = list.length ? list.length - 1 : -1;
  }
});

onMounted(() => {
  window.addEventListener("keydown", onKeydown);
});

onUnmounted(() => {
  window.removeEventListener("keydown", onKeydown);
});

function dotClassFor(id: string): string {
  const state = runtimes.get(id).state;
  if (state === "online") return "dot-online";
  if (state === "error") return "dot-error";
  if (state === "stopping") return "dot-info";
  if (activeState(state)) return "dot-warn";
  return "";
}

watch(
  () => route.query.profile,
  (value) => {
    if (
      typeof value === "string" &&
      profiles.items.some((p) => p.id === value)
    ) {
      selectProfile(value);
    }
  },
  { immediate: true },
);

watch(
  () => route.query.level,
  (value) => {
    if (
      typeof value === "string" &&
      levelOptions.some((opt) => opt.value === value)
    ) {
      minLevel.value = value;
    }
  },
  { immediate: true },
);
</script>

<template>
  <div class="page logs-page">
    <header class="page-header">
      <div>
        <div class="row">
          <h1 class="page-title">运行日志</h1>
          <StatusBadge v-if="currentState" :state="currentState" />
        </div>
        <p class="page-subtitle">
          {{ selectedName }} · 零截断虚拟渲染，当前内存缓冲上限
          {{ logs.maxLines.toLocaleString() }} 行。
        </p>
      </div>
      <div class="page-actions">
        <span v-if="selected === 'all'" class="actions-hint">
          选择单个连接后可编辑、重启、导出或清空日志
        </span>
        <template v-else>
          <button
            class="btn btn-secondary"
            type="button"
            @click="editSelectedProfile"
          >
            <Pencil :size="14" /> 编辑连接
          </button>
          <button
            class="btn btn-secondary"
            type="button"
            :disabled="selectedBusy"
            @click="restartSelectedProfile"
          >
            <span v-if="selectedBusy" class="spinner" />
            <RotateCw v-else :size="14" />
            {{ selectedBusy ? "重启中" : "重启" }}
          </button>
          <button
            class="btn btn-secondary"
            type="button"
            @click="exportLogs"
          >
            <ArrowDownToLine :size="14" /> 导出
          </button>
        </template>
      </div>
    </header>

    <div class="logs-layout">
      <aside class="profiles-rail panel">
        <div class="rail-head">
          <span class="label">日志来源</span>
          <span class="mono tiny subtle">{{ profiles.items.length + 1 }}</span>
        </div>
        <button
          class="source-item"
          :class="{ active: selected === 'all' }"
          :aria-current="selected === 'all' || undefined"
          type="button"
          @click="selectProfile('all')"
        >
          <span class="source-icon"><TerminalSquare :size="15" /></span>
          <span class="source-copy">
            <span>全部连接</span>
            <small>合并所有进程输出</small>
          </span>
          <span class="source-count mono">{{ logs.all.length.toLocaleString() }}</span>
        </button>
        <button
          v-for="profile in profiles.items"
          :key="profile.id"
          class="source-item"
          :class="{ active: selected === profile.id }"
          :aria-current="selected === profile.id || undefined"
          type="button"
          @click="selectProfile(profile.id)"
        >
          <span class="source-dot-slot">
            <span class="dot" :class="dotClassFor(profile.id)" />
          </span>
          <span class="source-copy">
            <span class="ellipsis" :title="profile.name">{{
              profile.name || "未命名连接"
            }}</span>
            <small class="mono ellipsis" :title="profile.server">{{
              profile.server
            }}</small>
            <small class="source-state">{{
              stateLabel(runtimes.get(profile.id).state)
            }}</small>
          </span>
          <span class="source-count mono">{{
            logs.get(profile.id).length.toLocaleString()
          }}</span>
        </button>

        <div class="rail-foot">
          <span class="hint mono">共 {{ total.toLocaleString() }} 行</span>
          <span v-if="loading" class="spinner" />
        </div>
      </aside>

      <section class="console-panel panel">
        <div class="console-toolbar">
          <SegmentedControl
            v-model="minLevel"
            :options="levelOptions"
            aria-label="日志等级"
          />

          <div class="search-cluster">
            <div
              class="search-box"
              :class="{ 'is-invalid': compiledQuery.active && !compiledQuery.valid }"
            >
              <Search :size="13" aria-hidden="true" />
              <input
                ref="searchInput"
                v-model="search"
                type="search"
                class="search-input"
                :class="{ mono: useRegex }"
                :placeholder="useRegex ? '正则检索… ( / )' : '搜索日志… ( / )'"
                aria-label="搜索日志"
                :aria-invalid="compiledQuery.active && !compiledQuery.valid"
                @keydown="onSearchKeydown"
              />
              <button
                v-if="search"
                class="clear-search"
                type="button"
                aria-label="清空日志搜索"
                @click="search = ''"
              >
                <X :size="13" aria-hidden="true" />
              </button>

              <div class="search-flags" role="group" aria-label="检索选项">
                <button
                  type="button"
                  class="flag-btn mono"
                  :class="{ active: caseSensitive }"
                  :aria-pressed="caseSensitive"
                  title="区分大小写"
                  @click="caseSensitive = !caseSensitive"
                >
                  Aa
                </button>
                <button
                  type="button"
                  class="flag-btn mono"
                  :class="{ active: useRegex }"
                  :aria-pressed="useRegex"
                  title="启用正则表达式"
                  @click="useRegex = !useRegex"
                >
                  .*
                </button>
                <button
                  type="button"
                  class="flag-btn flag-filter"
                  :class="{ active: filterMatchesOnly }"
                  :aria-pressed="filterMatchesOnly"
                  title="仅显示匹配行（关闭时保留上下文并高亮定位）"
                  @click="filterMatchesOnly = !filterMatchesOnly"
                >
                  <Filter :size="11" aria-hidden="true" />
                  <span>仅命中</span>
                </button>
              </div>
            </div>

            <div v-if="compiledQuery.active" class="match-nav">
              <span
                class="match-count mono"
                :class="{
                  'is-zero': !compiledQuery.valid || matchIndices.length === 0,
                }"
                role="status"
                aria-live="polite"
              >
                {{ matchCounterText }}
              </span>
              <button
                type="button"
                class="step-btn"
                :disabled="!matchIndices.length"
                aria-label="上一条命中"
                title="上一条命中 (Shift+Enter)"
                @click="stepMatch(-1)"
              >
                <ChevronUp :size="14" aria-hidden="true" />
              </button>
              <button
                type="button"
                class="step-btn"
                :disabled="!matchIndices.length"
                aria-label="下一条命中"
                title="下一条命中 (Enter)"
                @click="stepMatch(1)"
              >
                <ChevronDown :size="14" aria-hidden="true" />
              </button>
            </div>
          </div>

          <div class="toolbar-right">
            <button
              v-if="errorIndices.length > 0"
              class="toolbar-btn is-error-jump mono"
              :class="{ active: errorCursor >= 0 }"
              type="button"
              title="跳至下一条错误（Shift+点击上一条，快捷键 E）"
              @click="stepError($event.shiftKey ? -1 : 1)"
            >
              <TriangleAlert :size="13" aria-hidden="true" />
              <span>{{ errorButtonLabel }}</span>
            </button>
            <button
              class="toolbar-btn"
              :class="{ active: wrap }"
              :aria-pressed="wrap"
              type="button"
              title="切换自动换行"
              @click="wrap = !wrap"
            >
              <WrapText :size="14" aria-hidden="true" />
              <span class="toolbar-label">换行</span>
            </button>
            <button
              class="toolbar-btn"
              :class="{ active: follow }"
              :aria-pressed="follow"
              type="button"
              :title="follow ? '点击暂停自动跟随' : '点击恢复跟随最新日志'"
              @click="toggleFollow"
            >
              <ArrowDownToLine :size="14" aria-hidden="true" />
              <span class="toolbar-label">{{ follow ? "跟随中" : "跟随" }}</span>
            </button>
          </div>
        </div>

        <div
          v-if="compiledQuery.active && !compiledQuery.valid"
          class="regex-error-tip"
          role="alert"
        >
          <CircleAlert :size="14" aria-hidden="true" />
          <span class="mono">{{ compiledQuery.error }}</span>
        </div>

        <div v-if="recoveryHint" class="recovery-tip">
          <TriangleAlert :size="14" aria-hidden="true" />
          <span>{{ recoveryHint }}</span>
        </div>

        <div class="console-wrap">
          <LogConsole
            ref="consoleView"
            v-model:follow="follow"
            :entries="displayed"
            :wrap="wrap"
            :show-profile="selected === 'all'"
            :profile-name="profileName"
            :empty-text="emptyText"
            :query="compiledQuery"
            :match-set="matchSet"
            :active-match-row="activeMatchRow"
            :active-error-row="activeErrorRow"
            :focused-row="focusedRow"
            @row-jump="onRadarRowJump"
          />
        </div>

        <footer class="console-foot">
          <div class="foot-metrics mono">
            <span>{{ displayed.length.toLocaleString() }} / {{ total.toLocaleString() }} 行</span>
            <span v-if="compiledQuery.active && compiledQuery.valid" class="foot-chip is-match">
              命中 {{ matchIndices.length.toLocaleString() }}
            </span>
            <span v-if="errorIndices.length > 0" class="foot-chip is-err">
              错误 {{ errorIndices.length.toLocaleString() }}
            </span>
          </div>
          <span class="subtle small foot-note"
            >日志可能包含 vkey 派生凭据，导出前请确认分享范围。</span
          >
          <button
            v-if="selected !== 'all'"
            class="btn btn-ghost btn-sm clear-btn"
            type="button"
            :disabled="clearing || total === 0"
            :title="
              total === 0
                ? '当前没有可清空的日志'
                : '立即清空当前连接的界面内存日志（不影响落盘文件）'
            "
            @click="clear"
          >
            <span v-if="clearing" class="spinner" />
            <Eraser v-else :size="13" aria-hidden="true" /> 清空缓冲
          </button>
        </footer>
      </section>
    </div>
  </div>
</template>

<style scoped>
.logs-page {
  height: 100%;
  min-height: 480px;
  display: flex;
  flex-direction: column;
  padding-bottom: 24px;
}

.logs-layout {
  display: grid;
  grid-template-columns: 272px minmax(0, 1fr);
  gap: 13px;
  flex: 1;
  min-height: 0;
}

.profiles-rail {
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: auto;
  padding: 8px;
}

.rail-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 8px 10px;
}

.source-item {
  display: flex;
  flex: none;
  align-items: center;
  gap: 9px;
  width: 100%;
  padding: 9px 9px;
  border: 1.5px solid transparent;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text);
  text-align: left;
  transition:
    background var(--speed) var(--ease),
    border-color var(--speed) var(--ease),
    color var(--speed) var(--ease);
}

.source-item:hover {
  background: var(--surface-2);
  border-color: var(--border);
}

.source-item.active {
  background: var(--selected-bg);
  border-color: var(--selected-border);
  color: var(--selected-text);
}

.source-item.active .source-copy small,
.source-item.active .source-count {
  color: var(--selected-muted);
}

.source-item.active .source-icon {
  background: rgb(255 255 255 / 12%);
  color: var(--selected-accent);
}

[data-theme="light"] .source-item.active .dot {
  background: #c8c1b6;
}

[data-theme="light"] .source-item.active .dot-online {
  background: #4ef0aa;
}

[data-theme="light"] .source-item.active .dot-warn {
  background: #ffd15c;
}

[data-theme="light"] .source-item.active .dot-error {
  background: #ff9c87;
}

[data-theme="light"] .source-item.active .dot-info {
  background: #8ec5ff;
}

.source-icon {
  display: grid;
  place-items: center;
  width: 26px;
  height: 26px;
  flex: none;
  border-radius: var(--radius-sm);
  background: var(--bg-soft);
  color: var(--text-3);
}

.source-copy {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
  flex: 1;
  font-size: 13px;
}

.source-copy small {
  color: var(--text-3);
  font-size: 12px;
}

.source-copy .source-state {
  color: var(--text-2);
}

.source-count {
  color: var(--text-4);
  font-size: 12px;
  flex: none;
}

.source-dot-slot {
  display: grid;
  place-items: center;
  width: 26px;
  height: 26px;
  flex: none;
}

.source-dot-slot > .dot {
  width: 6px;
  height: 6px;
  flex: none;
}

.rail-foot {
  margin-top: auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 8px 4px;
  border-top: 1px solid var(--border-soft);
}

.console-panel {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
}

.console-toolbar {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 8px;
  padding: 9px 12px;
  border-bottom: 1.5px solid var(--border);
  background: var(--surface);
}

.search-cluster {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 5px;
  white-space: nowrap;
}

.search-box {
  display: flex;
  align-items: center;
  gap: 5px;
  flex: 1;
  min-width: 0;
  min-height: 34px;
  padding: 2px 4px 2px 8px;
  border: 1.5px solid var(--control-border);
  border-radius: var(--radius-sm);
  background: var(--bg-soft);
  color: var(--text-3);
  transition:
    border-color var(--speed) var(--ease),
    box-shadow var(--speed) var(--ease);
}

.search-box:hover {
  border-color: var(--border-strong);
}

.search-box:focus-within {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.search-box.is-invalid {
  border-color: var(--error);
  box-shadow: 0 0 0 3px var(--error-soft);
}

.search-input {
  min-width: 64px;
  width: 100%;
  height: 28px;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--text);
  font-size: 12.5px;
}

.search-input::-webkit-search-cancel-button {
  -webkit-appearance: none;
}

.clear-search {
  display: grid;
  place-items: center;
  width: 24px;
  height: 24px;
  flex: none;
  border: 0;
  border-radius: 2px;
  background: transparent;
  color: var(--text-3);
}

.clear-search:hover {
  background: var(--surface-hover);
  color: var(--text);
}

.search-flags {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  flex: none;
  padding-left: 4px;
  border-left: 1px solid var(--border);
}

.flag-btn {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  height: 24px;
  padding: 0 6px;
  border: 1px solid transparent;
  border-radius: 2px;
  background: transparent;
  color: var(--text-2);
  font-size: 11px;
  font-weight: 700;
  white-space: nowrap;
  transition:
    background var(--speed) var(--ease),
    color var(--speed) var(--ease),
    border-color var(--speed) var(--ease);
}

.flag-btn:hover {
  background: var(--surface-2);
  color: var(--text);
}

.flag-btn.active {
  background: var(--ink);
  border-color: var(--ink);
  color: var(--ink-on);
}

.match-nav {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  flex: none;
  min-height: 34px;
  padding: 2px;
  border: 1.5px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg-soft);
}

.match-count {
  padding: 0 6px;
  font-size: 11.5px;
  font-weight: 700;
  color: var(--text);
  white-space: nowrap;
}

.match-count.is-zero {
  color: var(--error);
}

.step-btn {
  display: grid;
  place-items: center;
  width: 24px;
  height: 26px;
  border: 1px solid transparent;
  border-radius: 2px;
  background: transparent;
  color: var(--text-2);
}

.step-btn:hover:not(:disabled) {
  background: var(--surface-2);
  border-color: var(--border);
  color: var(--text);
}

.step-btn:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}

.clear-btn {
  margin-left: auto;
  color: var(--text-2);
}

.toolbar-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 34px;
  padding: 0 10px;
  border: 1.5px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg-soft);
  color: var(--text-2);
  font-size: 12px;
  font-weight: 700;
  white-space: nowrap;
  transition:
    background var(--speed) var(--ease),
    border-color var(--speed) var(--ease),
    color var(--speed) var(--ease);
}

.toolbar-btn:hover {
  border-color: var(--border-strong);
  background: var(--surface-2);
  color: var(--text);
}

.toolbar-btn.active {
  color: var(--ink-on);
  background: var(--ink);
  border-color: var(--ink);
}

.toolbar-btn.is-error-jump {
  border-color: var(--error-border);
  background: var(--error-soft);
  color: var(--error);
}

.toolbar-btn.is-error-jump:hover,
.toolbar-btn.is-error-jump.active {
  border-color: var(--error);
  background: var(--error);
  color: var(--accent-on);
}

.actions-hint {
  display: inline-flex;
  align-items: center;
  color: var(--text-3);
  font-size: 12px;
  margin-right: 4px;
}

.regex-error-tip,
.recovery-tip {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 12px;
  border-bottom: 1px solid var(--error-border);
  background: var(--error-soft);
  color: var(--error);
  font-size: 12px;
}

.regex-error-tip > svg,
.recovery-tip > svg {
  flex: none;
}

.console-wrap {
  flex: 1;
  min-height: 0;
  border-bottom: 1px solid var(--border-soft);
}

.console-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 7px 12px;
  background: var(--surface);
  color: var(--text-3);
  font-size: 12px;
}

.foot-metrics {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex: none;
  white-space: nowrap;
}

.foot-chip {
  padding: 1px 6px;
  border-radius: 2px;
  border: 1px solid var(--border);
  font-size: 11px;
  font-weight: 700;
}

.foot-chip.is-match {
  background: var(--log-mark-bg);
  border-color: var(--log-mark-underline);
  color: var(--log-mark-text);
}

.foot-chip.is-err {
  background: var(--error-soft);
  border-color: var(--error-border);
  color: var(--error);
}

.foot-note {
  flex: 1;
  min-width: 0;
}

@media (max-width: 1180px) {
  .console-toolbar {
    grid-template-columns: auto minmax(0, 1fr);
    row-gap: 8px;
  }

  .toolbar-right {
    justify-self: end;
  }

  .search-cluster {
    grid-column: 1 / -1;
    order: 3;
  }
}

@media (max-width: 1000px) {
  .logs-layout {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto minmax(0, 1fr);
  }

  .profiles-rail {
    flex-direction: row;
    flex-wrap: nowrap;
    align-items: center;
    gap: 6px;
    padding: 8px;
    max-height: none;
    overflow-x: auto;
    overflow-y: hidden;
  }

  .rail-head,
  .rail-foot {
    display: none;
  }

  .source-item {
    width: auto;
    max-width: none;
    flex: none;
    padding: 6px 10px 6px 6px;
    white-space: nowrap;
  }

  .source-icon,
  .source-dot-slot {
    width: 20px;
    height: 20px;
  }

  .source-copy small,
  .source-count {
    display: none;
  }
}

@media (max-width: 560px) {
  .logs-page {
    min-height: 540px;
  }

  .toolbar-btn {
    min-height: 36px;
    padding: 0 10px;
  }

  .console-toolbar {
    grid-template-columns: minmax(0, 1fr);
  }

  .console-toolbar :deep(.segmented) {
    width: 100%;
  }

  .console-toolbar :deep(.segmented-item) {
    flex: 1;
  }

  .toolbar-right {
    justify-self: stretch;
    flex-wrap: wrap;
  }

  .search-cluster {
    flex-wrap: wrap;
  }

  .flag-filter span {
    display: none;
  }

  .flag-btn {
    min-height: 32px;
    min-width: 32px;
    justify-content: center;
  }

  .step-btn {
    width: 32px;
    height: 32px;
  }

  .console-foot {
    flex-wrap: wrap;
    gap: 6px 10px;
  }

  .foot-note {
    flex-basis: 100%;
    order: 3;
  }
}
</style>
