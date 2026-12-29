<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ArrowDownToLine,
  Eraser,
  Pencil,
  RotateCw,
  Search,
  TerminalSquare,
  TriangleAlert,
  WrapText,
  X,
} from "lucide-vue-next";
import type { LogEntry } from "@/lib/types";
import { activeState, errorRecoveryHint, levelRank, stateLabel } from "@/lib/format";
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
const follow = ref(true);
const wrap = ref(true);
const loading = ref(false);
const clearing = ref(false);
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

function sourceEntries(): LogEntry[] {
  if (selected.value === "all") return logs.all;
  return logs.get(selected.value);
}

const matches = computed(() => {
  const threshold = levelRank(minLevel.value);
  const q = search.value.trim().toLowerCase();
  return sourceEntries().filter((entry) =>
    levelRank(entry.level) >= threshold &&
    (!q || entry.text.toLowerCase().includes(q) || entry.level.includes(q)),
  );
});

const filtered = computed(() => matches.value.slice(-3000));
const total = computed(() => sourceEntries().length);
const truncated = computed(() => matches.value.length > 3000);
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
  consoleView.value?.scrollToBottom();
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
  }
}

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
          {{ selectedName }} · 最新日志实时追加，当前内存缓冲上限
          {{ logs.maxLines }} 行。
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
          <span class="source-count mono">{{ logs.all.length }}</span>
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
            <span class="ellipsis" :title="profile.name">{{ profile.name || "未命名连接" }}</span>
            <small class="mono ellipsis" :title="profile.server">{{ profile.server }}</small>
            <small class="source-state">{{ stateLabel(runtimes.get(profile.id).state) }}</small>
          </span>
          <span class="source-count mono">{{
            logs.get(profile.id).length
          }}</span>
        </button>

        <div class="rail-foot">
          <span class="hint">共 {{ total }} 行</span>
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
            <div class="search-box">
              <Search :size="13" />
              <input
                ref="searchInput"
                v-model="search"
                type="search"
                class="search-input"
                placeholder="搜索日志… ( / )"
                aria-label="搜索日志"
              />
              <button
                v-if="search"
                class="clear-search"
                type="button"
                aria-label="清空日志搜索"
                @click="search = ''"
              >
                <X :size="13" />
              </button>
            </div>
          <div class="toolbar-right">
            <button
              class="toolbar-btn"
              :class="{ active: wrap }"
              :aria-pressed="wrap"
              type="button"
              title="切换自动换行"
              @click="wrap = !wrap"
            >
              <WrapText :size="14" />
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
              <ArrowDownToLine :size="14" />
              <span class="toolbar-label">{{ follow ? "跟随中" : "跟随" }}</span>
            </button>
          </div>
        </div>

        <div v-if="recoveryHint" class="recovery-tip">
          <TriangleAlert :size="14" />
          <span>{{ recoveryHint }}</span>
        </div>

        <div v-if="truncated" class="truncate-tip">
          仅渲染最后 3000 行（当前上限 {{ logs.maxLines }} 行），更多日志请在磁盘文件中查看。
        </div>

        <div class="console-wrap">
          <LogConsole
            ref="consoleView"
            v-model:follow="follow"
            :entries="filtered"
            :wrap="wrap"
            :show-profile="selected === 'all'"
            :profile-name="profileName"
            :empty-text="emptyText"
          />
        </div>

        <footer class="console-foot">
          <span class="mono">{{ filtered.length }} / {{ total }} 行</span>
          <span class="subtle small foot-note"
            >日志可能包含 vkey 派生凭据，导出前请确认分享范围。</span
          >
          <button
            v-if="selected !== 'all'"
            class="btn btn-ghost btn-sm clear-btn"
            type="button"
            :disabled="clearing || total === 0"
            :title="total === 0 ? '当前没有可清空的日志' : '立即清空当前连接的界面内存日志（不影响落盘文件）'"
            @click="clear"
          >
            <span v-if="clearing" class="spinner" />
            <Eraser v-else :size="13" /> 清空缓冲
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
  border-bottom: 1px solid var(--border-soft);
  background: var(--surface);
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 4px;
  white-space: nowrap;
}

.search-box {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 0 8px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg-soft);
  color: var(--text-3);
}

.search-box:focus-within {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.search-input {
  min-width: 0;
  width: 100%;
  height: 30px;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--text);
  font-size: 13px;
}

.search-input::-webkit-search-cancel-button {
  -webkit-appearance: none;
}

.clear-search {
  display: grid;
  place-items: center;
  width: 30px;
  height: 30px;
  flex: none;
  border: 0;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-3);
}

.clear-search:hover {
  background: var(--surface-hover);
  color: var(--text);
}

.clear-btn {
  margin-left: auto;
  color: var(--text-2);
}

.toolbar-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 32px;
  padding: 0 9px;
  border: 1.5px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg-soft);
  color: var(--text-2);
  font-size: 12px;
  font-weight: 700;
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

.actions-hint {
  display: inline-flex;
  align-items: center;
  color: var(--text-3);
  font-size: 12px;
  margin-right: 4px;
}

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

.recovery-tip > svg {
  flex: none;
}

.truncate-tip {
  padding: 5px 12px;
  border-bottom: 1px solid var(--border-soft);
  background: var(--warn-soft);
  color: var(--warn);
  font-size: 12px;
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

.foot-note {
  flex: 1;
  min-width: 0;
}

.console-foot .mono {
  white-space: nowrap;
  flex: none;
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
    min-height: 38px;
    padding: 0 11px;
  }

  .console-toolbar {
    grid-template-columns: minmax(0, 1fr) auto;
  }

  .console-toolbar :deep(.segmented) {
    grid-column: 1 / -1;
  }

  .console-toolbar :deep(.segmented-item) {
    flex: 1;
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
