<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
} from "vue";
import { ArrowDown, Check, Copy, Terminal } from "lucide-vue-next";
import type { LogEntry } from "@/lib/types";
import { formatTime, levelLabel } from "@/lib/format";
import {
  entryKey,
  findTextRanges,
  splitHighlightSegments,
  type CompiledLogQuery,
} from "@/lib/log-search";
import { VirtualLogLayout } from "@/lib/virtual-log";
import LogRadarRail from "./LogRadarRail.vue";

const props = withDefaults(
  defineProps<{
    entries: LogEntry[];
    wrap?: boolean;
    follow?: boolean;
    showProfile?: boolean;
    profileName?: (id?: string) => string;
    emptyText?: string;
    query?: CompiledLogQuery | null;
    matchSet?: Set<number>;
    activeMatchRow?: number;
    activeErrorRow?: number;
    focusedRow?: number;
  }>(),
  {
    wrap: false,
    follow: true,
    showProfile: false,
    profileName: () => "",
    emptyText: "还没有日志。启动连接后，npc 输出会实时出现在这里。",
    query: null,
    matchSet: undefined,
    activeMatchRow: -1,
    activeErrorRow: -1,
    focusedRow: -1,
  },
);

const emit = defineEmits<{
  "update:follow": [value: boolean];
  rowJump: [index: number];
}>();

const ROW_FIXED_HEIGHT = 23;
const LINE_HEIGHT_PX = 20.4;
const ROW_PAD_Y = 2.6;
const OVERSCAN = 14;

const supportsCustomHighlights =
  typeof window !== "undefined" &&
  typeof CSS !== "undefined" &&
  "highlights" in CSS &&
  typeof Highlight !== "undefined" &&
  typeof Range !== "undefined";

const viewport = ref<HTMLElement | null>(null);
const sliceEl = ref<HTMLElement | null>(null);
const scrollTop = ref(0);
const viewportHeight = ref(420);
const viewportWidth = ref(720);
const layoutVersion = ref(0);
const unseenCount = ref(0);
const copiedKey = ref("");

const layout = new VirtualLogLayout();
let prevFirstKey = "";
let prevLastKey = "";
let prevLength = 0;
let suppressScrollSync = false;
let resizeObserver: ResizeObserver | null = null;
let copyTimer = 0;
let scrollRaf = 0;
let measureRaf = 0;

function estimateCols(): number {
  const gutterPx = props.showProfile ? 290 : 185;
  const usable = Math.max(160, viewportWidth.value - gutterPx);
  // JetBrains Mono 12px average char width ~7.3px
  return Math.max(18, Math.floor(usable / 7.3));
}

function syncLayout(forceReset = false): void {
  const list = props.entries;
  const len = list.length;
  const firstKey = len ? entryKey(list[0]) : "";
  const lastKey = len ? entryKey(list[len - 1]) : "";

  const isTailAppend =
    !forceReset &&
    prevLength > 0 &&
    len > prevLength &&
    firstKey === prevFirstKey &&
    entryKey(list[prevLength - 1]) === prevLastKey;

  if (isTailAppend) {
    const added = list.slice(prevLength);
    layout.append(added.map((e) => e.text));
    if (!props.follow) {
      unseenCount.value += added.length;
    }
  } else {
    layout.reset(
      list.map((e) => e.text),
      {
        wrap: props.wrap,
        fixedHeight: ROW_FIXED_HEIGHT,
        lineHeight: LINE_HEIGHT_PX,
        padY: ROW_PAD_Y,
        cols: estimateCols(),
      },
    );
    unseenCount.value = 0;
  }

  prevLength = len;
  prevFirstKey = firstKey;
  prevLastKey = lastKey;
  layoutVersion.value += 1;
}

const slice = computed(() => {
  // Depend on layoutVersion to recompute after layout mutations
  void layoutVersion.value;
  return layout.getVisibleSlice(scrollTop.value, viewportHeight.value, OVERSCAN);
});

const visibleItems = computed(() => {
  const { start, end } = slice.value;
  const list = props.entries;
  const out: Array<{ entry: LogEntry; index: number; key: string }> = [];
  for (let i = start; i < end; i++) {
    const entry = list[i];
    if (!entry) continue;
    out.push({ entry, index: i, key: entryKey(entry) });
  }
  return out;
});

const totalHeight = computed(() => slice.value.totalHeight);

const viewportStartRatio = computed(() => {
  const total = totalHeight.value;
  if (total <= 0) return 0;
  return Math.max(0, Math.min(1, scrollTop.value / total));
});

const viewportEndRatio = computed(() => {
  const total = totalHeight.value;
  if (total <= 0) return 1;
  return Math.max(
    viewportStartRatio.value,
    Math.min(1, (scrollTop.value + viewportHeight.value) / total),
  );
});

const lineNumWidthCh = computed(() =>
  Math.max(2, String(Math.max(1, props.entries.length)).length),
);

function nearBottom(): boolean {
  const el = viewport.value;
  if (!el) return true;
  return el.scrollHeight - el.scrollTop - el.clientHeight < 40;
}

function scrollToBottom(): void {
  const el = viewport.value;
  if (!el) return;
  suppressScrollSync = true;
  const maxTop = Math.max(0, layout.getTotalHeight() - el.clientHeight);
  el.scrollTop = maxTop;
  scrollTop.value = el.scrollTop;
  unseenCount.value = 0;
  window.requestAnimationFrame(() => {
    const target = viewport.value;
    if (target && props.follow) {
      target.scrollTop = Math.max(0, target.scrollHeight - target.clientHeight);
      scrollTop.value = target.scrollTop;
    }
    suppressScrollSync = false;
  });
}

async function scrollToIndex(
  index: number,
  align: "center" | "nearest" = "center",
): Promise<void> {
  const el = viewport.value;
  if (!el || index < 0 || index >= props.entries.length) return;
  const apply = () => {
    const rowTop = layout.getOffset(index);
    const rowH = layout.getRowHeight(index);
    const vh = el.clientHeight || viewportHeight.value;
    if (align === "nearest") {
      if (rowTop >= el.scrollTop && rowTop + rowH <= el.scrollTop + vh) {
        return;
      }
    }
    const targetTop =
      align === "center"
        ? Math.max(0, rowTop - Math.max(0, (vh - rowH) / 2))
        : Math.max(0, rowTop);
    el.scrollTop = targetTop;
    scrollTop.value = el.scrollTop;
  };
  apply();
  // Refine once after wrapped row heights around target are measured
  if (props.wrap) {
    await nextTick();
    measureRenderedRows();
    apply();
  }
}

defineExpose({ scrollToBottom, scrollToIndex });

function jumpToLatest(): void {
  unseenCount.value = 0;
  if (!props.follow) emit("update:follow", true);
  scrollToBottom();
}

function onScroll(): void {
  const el = viewport.value;
  if (!el) return;
  if (!scrollRaf) {
    scrollRaf = window.requestAnimationFrame(() => {
      scrollRaf = 0;
      const current = viewport.value;
      if (!current) return;
      scrollTop.value = current.scrollTop;
      if (suppressScrollSync) return;
      if (!props.follow) {
        if (nearBottom()) {
          unseenCount.value = 0;
          emit("update:follow", true);
        }
      } else if (!nearBottom()) {
        emit("update:follow", false);
      }
    });
  }
}

function onRadarSeek(ratio: number): void {
  const el = viewport.value;
  if (!el || !props.entries.length) return;
  const maxTop = Math.max(0, layout.getTotalHeight() - el.clientHeight);
  const nextTop = Math.max(0, Math.min(maxTop, ratio * maxTop));
  el.scrollTop = nextTop;
  scrollTop.value = el.scrollTop;
  const atEnd = maxTop - nextTop < 40;
  if (atEnd) {
    unseenCount.value = 0;
    if (!props.follow) emit("update:follow", true);
  } else if (props.follow) {
    emit("update:follow", false);
  }
}

function onRadarJump(index: number): void {
  if (props.follow && index < props.entries.length - 1) {
    emit("update:follow", false);
  }
  void scrollToIndex(index, "center");
  emit("rowJump", index);
}

function measureRenderedRows(): void {
  if (!props.wrap || !sliceEl.value || !viewport.value) return;
  const nodes = sliceEl.value.querySelectorAll<HTMLElement>("[data-row-index]");
  if (!nodes.length) return;

  // Batch DOM reads first to avoid layout thrashing
  const measurements: Array<{ index: number; height: number }> = [];
  for (const node of nodes) {
    const idx = Number(node.dataset.rowIndex);
    if (!Number.isInteger(idx)) continue;
    const h = node.getBoundingClientRect().height;
    if (h > 0) measurements.push({ index: idx, height: h });
  }

  let anchorDelta = 0;
  let mutated = false;
  const currentScrollTop = viewport.value.scrollTop;

  for (const { index, height } of measurements) {
    const rowTopBefore = layout.getOffset(index);
    const delta = layout.setMeasuredHeight(index, height);
    if (delta !== 0) {
      mutated = true;
      if (rowTopBefore < currentScrollTop) {
        anchorDelta += delta;
      }
    }
  }

  if (mutated) {
    layoutVersion.value += 1;
    if (props.follow) {
      scrollToBottom();
    } else if (anchorDelta !== 0 && viewport.value) {
      viewport.value.scrollTop += anchorDelta;
      scrollTop.value = viewport.value.scrollTop;
    }
  }
}

function scheduleMeasure(): void {
  if (!props.wrap || typeof window === "undefined") return;
  if (measureRaf) return;
  measureRaf = window.requestAnimationFrame(() => {
    measureRaf = 0;
    measureRenderedRows();
  });
}

function clearCustomHighlights(): void {
  if (!supportsCustomHighlights) return;
  CSS.highlights.delete("npc-log-match");
  CSS.highlights.delete("npc-log-match-active");
}

function updateCustomHighlights(): void {
  if (!supportsCustomHighlights) return;
  const query = props.query;
  const container = sliceEl.value;
  if (!container || !query || !query.active || !query.valid) {
    clearCustomHighlights();
    return;
  }

  const allRanges: Range[] = [];
  const activeRanges: Range[] = [];
  const rowNodes = container.querySelectorAll<HTMLElement>("[data-row-index]");

  for (const rowNode of rowNodes) {
    const rowIndex = Number(rowNode.dataset.rowIndex);
    const textHost = rowNode.querySelector<HTMLElement>(".log-text");
    if (!textHost) continue;
    const walker = document.createTreeWalker(textHost, NodeFilter.SHOW_TEXT);
    const textNode = walker.nextNode() as Text | null;
    if (!textNode || !textNode.data) continue;
    const ranges = findTextRanges(textNode.data, query);
    if (!ranges.length) continue;

    const isActiveRow = rowIndex === props.activeMatchRow;
    for (let r = 0; r < ranges.length; r++) {
      const [start, end] = ranges[r];
      if (end > textNode.data.length) continue;
      const range = new Range();
      range.setStart(textNode, start);
      range.setEnd(textNode, end);
      if (isActiveRow && r === 0) {
        activeRanges.push(range);
      } else {
        allRanges.push(range);
      }
    }
  }

  if (allRanges.length) {
    const h = new Highlight(...allRanges);
    h.priority = 0;
    CSS.highlights.set("npc-log-match", h);
  } else {
    CSS.highlights.delete("npc-log-match");
  }

  if (activeRanges.length) {
    const active = new Highlight(...activeRanges);
    active.priority = 1;
    CSS.highlights.set("npc-log-match-active", active);
  } else {
    CSS.highlights.delete("npc-log-match-active");
  }
}

function fallbackSegments(text: string) {
  if (supportsCustomHighlights || !props.query?.active || !props.query.valid) {
    return null;
  }
  const ranges = findTextRanges(text, props.query);
  if (!ranges.length) return null;
  return splitHighlightSegments(text, ranges);
}

async function copyLine(entry: LogEntry, key: string): Promise<void> {
  const parts = [formatTime(entry.time), levelLabel(entry.level)];
  if (props.showProfile) parts.push(props.profileName(entry.profileId));
  parts.push(entry.text);
  const formatted = parts.join(" ");
  try {
    await navigator.clipboard?.writeText(formatted);
    copiedKey.value = key;
    if (copyTimer) window.clearTimeout(copyTimer);
    copyTimer = window.setTimeout(() => {
      copiedKey.value = "";
    }, 1500);
  } catch {
    // Clipboard unavailable in restricted context
  }
}

watch(
  () => props.entries,
  async () => {
    syncLayout(false);
    await nextTick();
    if (props.follow) {
      scrollToBottom();
    }
    scheduleMeasure();
    updateCustomHighlights();
  },
  { flush: "post" },
);

watch(
  () => props.wrap,
  async () => {
    const anchorIndex = layout.findIndexAtOffset(scrollTop.value);
    syncLayout(true);
    await nextTick();
    if (props.follow) {
      scrollToBottom();
    } else if (viewport.value) {
      viewport.value.scrollTop = layout.getOffset(anchorIndex);
      scrollTop.value = viewport.value.scrollTop;
    }
    scheduleMeasure();
    updateCustomHighlights();
  },
);

watch(
  () => props.follow,
  async (follow) => {
    if (follow) {
      unseenCount.value = 0;
      await nextTick();
      scrollToBottom();
    }
  },
);

watch(
  [visibleItems, () => props.query, () => props.activeMatchRow],
  async () => {
    await nextTick();
    scheduleMeasure();
    updateCustomHighlights();
  },
);

onMounted(() => {
  syncLayout(true);
  const el = viewport.value;
  if (el) {
    viewportHeight.value = el.clientHeight || 420;
    viewportWidth.value = el.clientWidth || 720;
    if (typeof ResizeObserver !== "undefined") {
      resizeObserver = new ResizeObserver((entries) => {
        const rect = entries[0]?.contentRect;
        if (!rect) return;
        const widthChanged = Math.abs(rect.width - viewportWidth.value) > 12;
        viewportHeight.value = Math.max(120, rect.height);
        viewportWidth.value = Math.max(200, rect.width);
        if (props.wrap && widthChanged) {
          const anchor = layout.findIndexAtOffset(scrollTop.value);
          syncLayout(true);
          void nextTick(() => {
            if (props.follow) scrollToBottom();
            else if (viewport.value) {
              viewport.value.scrollTop = layout.getOffset(anchor);
              scrollTop.value = viewport.value.scrollTop;
            }
            scheduleMeasure();
          });
        }
      });
      resizeObserver.observe(el);
    }
  }
  void nextTick(() => {
    if (props.follow) scrollToBottom();
    scheduleMeasure();
    updateCustomHighlights();
  });
});

onBeforeUnmount(() => {
  clearCustomHighlights();
  resizeObserver?.disconnect();
  if (copyTimer) window.clearTimeout(copyTimer);
  if (scrollRaf) window.cancelAnimationFrame(scrollRaf);
  if (measureRaf) window.cancelAnimationFrame(measureRaf);
});
</script>

<template>
  <div class="console-frame">
    <div
      ref="viewport"
      class="console"
      role="region"
      aria-label="日志内容"
      tabindex="0"
      :class="{ wrap }"
      @scroll="onScroll"
    >
      <div v-if="!entries.length" class="console-empty" role="status">
        <Terminal :size="24" :stroke-width="1.5" />
        <p>{{ emptyText }}</p>
      </div>

      <div
        v-else
        class="virtual-spacer"
        :style="{ height: totalHeight + 'px' }"
      >
        <div
          ref="sliceEl"
          class="console-lines"
          :style="{ transform: `translateY(${slice.topOffset}px)` }"
        >
          <div
            v-for="item in visibleItems"
            :key="item.key"
            :data-row-index="item.index"
            class="log-line"
            :class="[
              'log-' + item.entry.level,
              {
                'is-match': matchSet?.has(item.index),
                'is-active-match': item.index === activeMatchRow,
                'is-active-error': item.index === activeErrorRow,
                'is-focused': item.index === focusedRow,
              },
            ]"
          >
            <span
              class="log-index mono"
              :style="{ minWidth: lineNumWidthCh + 'ch' }"
              aria-hidden="true"
            >{{ item.index + 1 }}</span>
            <span class="log-time mono">{{ formatTime(item.entry.time) }}</span>
            <span class="log-level mono">{{ levelLabel(item.entry.level) }}</span>
            <span v-if="showProfile" class="log-profile mono">{{
              profileName(item.entry.profileId)
            }}</span>
            <span v-if="fallbackSegments(item.entry.text)" class="log-text">
              <template
                v-for="(seg, sIdx) in fallbackSegments(item.entry.text)"
                :key="sIdx"
              >
                <mark
                  v-if="seg.matched"
                  class="log-mark"
                  :class="{
                    'is-active': item.index === activeMatchRow && sIdx <= 1,
                  }"
                >{{ seg.text }}</mark>
                <template v-else>{{ seg.text }}</template>
              </template>
            </span>
            <span v-else class="log-text">{{ item.entry.text }}</span>

            <button
              class="copy-line-btn"
              type="button"
              :aria-label="'复制第 ' + (item.index + 1) + ' 行日志'"
              :title="copiedKey === item.key ? '已复制' : '复制此行'"
              @click.stop="copyLine(item.entry, item.key)"
            >
              <Check v-if="copiedKey === item.key" :size="12" aria-hidden="true" />
              <Copy v-else :size="12" aria-hidden="true" />
            </button>
          </div>
        </div>
      </div>
    </div>

    <Transition name="tail-jump">
      <button
        v-if="!follow && entries.length"
        type="button"
        class="tail-jump-btn mono"
        :class="{ 'has-unseen': unseenCount > 0 }"
        @click="jumpToLatest"
      >
        <ArrowDown :size="13" aria-hidden="true" />
        <span>{{
          unseenCount > 0 ? `新日志 +${unseenCount} · 回到最新` : "回到最新"
        }}</span>
      </button>
    </Transition>

    <LogRadarRail
      :entries="entries"
      :match-set="matchSet"
      :active-match-row="activeMatchRow"
      :active-error-row="activeErrorRow"
      :focused-row="focusedRow"
      :viewport-start-ratio="viewportStartRatio"
      :viewport-end-ratio="viewportEndRatio"
      @seek-ratio="onRadarSeek"
      @jump-row="onRadarJump"
    />
  </div>
</template>

<style scoped>
.console-frame {
  position: relative;
  display: flex;
  height: 100%;
  min-height: 0;
  min-width: 0;
  background: var(--console-bg);
}

.console {
  flex: 1;
  height: 100%;
  min-height: 0;
  min-width: 0;
  overflow: auto;
  background: var(--console-bg);
  color: var(--console-text);
  font-family: var(--font-mono);
  font-size: 12px;
  line-height: 1.7;
  contain: layout style;
}

.console:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}

.virtual-spacer {
  position: relative;
  width: 100%;
  min-width: max-content;
}

.console.wrap .virtual-spacer {
  min-width: 0;
}

.console-lines {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  min-width: max-content;
  padding: 6px 10px;
  will-change: transform;
}

.console.wrap .console-lines {
  min-width: 0;
  width: 100%;
}

.log-line {
  position: relative;
  display: flex;
  align-items: flex-start;
  gap: 9px;
  padding: 1px 30px 1px 6px;
  border-top: 1px solid transparent;
  border-bottom: 1px solid transparent;
  white-space: nowrap;
}

.console.wrap .log-line {
  white-space: pre-wrap;
  word-break: break-word;
}

.log-line:hover {
  background: var(--surface-2);
}

.log-line.is-match {
  background: color-mix(in srgb, var(--log-mark-bg) 18%, transparent);
}

.log-line.is-focused,
.log-line.is-active-match,
.log-line.is-active-error {
  background: var(--log-focus-bg);
  border-top-color: var(--log-focus-border);
  border-bottom-color: var(--log-focus-border);
}

.log-index {
  flex: none;
  text-align: right;
  color: var(--text-4);
  font-size: 11px;
  padding-top: 1px;
  user-select: none;
  opacity: 0.78;
}

.log-time {
  flex: none;
  color: var(--console-muted);
  font-size: 12px;
}

.log-level {
  flex: none;
  width: 26px;
  color: var(--console-muted);
  font-size: 12px;
  font-weight: 700;
}

.log-debug .log-level,
.log-debug .log-text {
  color: var(--text-3);
}

.log-info .log-level {
  color: var(--info);
}

.log-info .log-text {
  color: var(--console-text);
}

.log-warn .log-level,
.log-warn .log-text {
  color: var(--warn);
}

.log-error .log-level,
.log-error .log-text {
  color: var(--error);
}

.log-fatal .log-level,
.log-fatal .log-text,
.log-panic .log-level,
.log-panic .log-text {
  color: var(--error);
  font-weight: 700;
}

.log-profile {
  flex: none;
  white-space: nowrap;
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--text-2);
  font-size: 12px;
}

.log-text {
  color: var(--console-text);
  min-width: 0;
  flex: 1;
}

.log-mark {
  background: var(--log-mark-bg);
  color: var(--log-mark-text);
  text-decoration: underline;
  text-decoration-color: var(--log-mark-underline);
  border-radius: 1px;
}

.log-mark.is-active {
  background: var(--log-mark-active-bg);
  color: var(--log-mark-active-text);
  text-decoration-color: var(--log-mark-active-text);
}

.copy-line-btn {
  position: absolute;
  right: 4px;
  top: 50%;
  transform: translateY(-50%);
  display: inline-grid;
  place-items: center;
  width: 22px;
  height: 20px;
  border: 1px solid var(--border);
  border-radius: 2px;
  background: var(--surface);
  color: var(--text-2);
  opacity: 0;
  transition: opacity 120ms var(--ease);
}

.log-line:hover .copy-line-btn,
.log-line:focus-within .copy-line-btn,
.copy-line-btn:focus-visible {
  opacity: 1;
}

.copy-line-btn:hover {
  border-color: var(--border-strong);
  color: var(--text);
}

.tail-jump-btn {
  position: absolute;
  right: 40px;
  bottom: 12px;
  z-index: 15;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 30px;
  padding: 0 11px;
  border: 1.5px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: var(--ink);
  color: var(--ink-on);
  font-size: 11.5px;
  font-weight: 700;
  box-shadow: var(--shadow-md);
  transition:
    transform 150ms var(--ease),
    opacity 150ms var(--ease);
}

.tail-jump-btn:hover {
  opacity: 0.92;
}

.tail-jump-btn:active {
  transform: translateY(1px);
}

.tail-jump-enter-active,
.tail-jump-leave-active {
  transition:
    opacity 150ms var(--ease),
    transform 150ms var(--ease);
}

.tail-jump-enter-from,
.tail-jump-leave-to {
  opacity: 0;
  transform: translateY(6px);
}

.console-empty {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  color: var(--text-2);
  font-family: var(--font-sans);
  font-size: 13px;
  text-align: center;
  padding: 30px;
}

.console-empty p {
  max-width: 420px;
  line-height: 1.6;
}

@media (max-width: 530px) {
  .console.wrap .log-line {
    flex-wrap: wrap;
    row-gap: 0;
    padding-block: 4px;
    padding-right: 6px;
  }

  .console.wrap .log-text {
    flex-basis: 100%;
    overflow-wrap: anywhere;
  }

  .copy-line-btn {
    display: none;
  }

  .tail-jump-btn {
    right: 26px;
    bottom: 8px;
    min-height: 26px;
    padding: 0 8px;
    font-size: 11px;
  }

  .tail-jump-btn:not(.has-unseen) {
    display: none;
  }
}
</style>
