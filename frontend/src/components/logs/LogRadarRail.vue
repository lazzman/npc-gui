<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import type { LogEntry } from "@/lib/types";
import { formatTime, isErrorLevel, levelLabel } from "@/lib/format";

const props = withDefaults(
  defineProps<{
    entries: LogEntry[];
    matchSet?: Set<number>;
    activeMatchRow?: number;
    activeErrorRow?: number;
    focusedRow?: number;
    viewportStartRatio: number;
    viewportEndRatio: number;
  }>(),
  {
    matchSet: undefined,
    activeMatchRow: -1,
    activeErrorRow: -1,
    focusedRow: -1,
  },
);

const emit = defineEmits<{
  seekRatio: [ratio: number];
  jumpRow: [index: number];
}>();

const railEl = ref<HTMLElement | null>(null);
const canvasEl = ref<HTMLCanvasElement | null>(null);
const dragging = ref(false);
const hoverY = ref<number | null>(null);
const hoverIndex = ref<number>(-1);
const railWidth = ref(28);
const railHeight = ref(320);

let resizeObserver: ResizeObserver | null = null;
let themeObserver: MutationObserver | null = null;
let rafId = 0;

// Bucket summary cached per paint for fast hover inspection
interface BucketHit {
  errorIndex: number;
  warnIndex: number;
  matchIndex: number;
  sampleIndex: number;
}
let bucketHits: BucketHit[] = [];
let lastBucketCount = 0;

const hoveredEntry = computed(() => {
  if (hoverIndex.value < 0 || hoverIndex.value >= props.entries.length) {
    return null;
  }
  return props.entries[hoverIndex.value];
});

const tooltipTop = computed(() => {
  if (hoverY.value === null) return 0;
  const maxTop = Math.max(8, railHeight.value - 66);
  return Math.max(8, Math.min(maxTop, hoverY.value - 24));
});

const ariaValueNow = computed(() =>
  Math.round(Math.max(0, Math.min(100, props.viewportStartRatio * 100))),
);

const ariaValueText = computed(() => {
  if (!props.entries.length) return "暂无日志";
  const line = Math.min(
    props.entries.length,
    Math.max(1, Math.floor(props.viewportStartRatio * props.entries.length) + 1),
  );
  return `第 ${line} 行，共 ${props.entries.length} 行`;
});

function readPalette() {
  const target = railEl.value ?? document.documentElement;
  const style = getComputedStyle(target);
  const dark = document.documentElement.getAttribute("data-theme") === "dark";
  return {
    bg: style.getPropertyValue("--bg-soft").trim() || (dark ? "#18191e" : "#e7e7e3"),
    laneRule: style.getPropertyValue("--border-soft").trim() || (dark ? "#2b2e38" : "#dedcd6"),
    borderStrong: style.getPropertyValue("--border-strong").trim() || (dark ? "#767c8d" : "#171614"),
    ink: style.getPropertyValue("--ink").trim() || (dark ? "#f3eee4" : "#171614"),
    warn: style.getPropertyValue("--warn").trim() || (dark ? "#f2be5c" : "#8a5406"),
    error: style.getPropertyValue("--error").trim() || (dark ? "#ff8873" : "#b42614"),
    match: style.getPropertyValue("--accent-2").trim() || (dark ? "#f0b132" : "#945d05"),
    accent: style.getPropertyValue("--accent").trim() || (dark ? "#f07655" : "#b33010"),
    density: dark ? "rgba(243, 238, 228, 0.14)" : "rgba(23, 22, 20, 0.11)",
    lensFill: dark ? "rgba(243, 238, 228, 0.13)" : "rgba(23, 22, 20, 0.09)",
    hoverLine: dark ? "rgba(243, 238, 228, 0.45)" : "rgba(23, 22, 20, 0.45)",
  };
}

function scheduleDraw(): void {
  if (typeof window === "undefined") return;
  if (document.hidden) return;
  if (rafId) return;
  rafId = window.requestAnimationFrame(() => {
    rafId = 0;
    draw();
  });
}

function draw(): void {
  const canvas = canvasEl.value;
  if (!canvas) return;
  const w = Math.max(16, Math.round(railWidth.value));
  const h = Math.max(40, Math.round(railHeight.value));
  const dpr = Math.min(window.devicePixelRatio || 1, 3);
  const pixelW = Math.round(w * dpr);
  const pixelH = Math.round(h * dpr);
  if (canvas.width !== pixelW || canvas.height !== pixelH) {
    canvas.width = pixelW;
    canvas.height = pixelH;
  }
  if (typeof navigator !== "undefined" && /jsdom/i.test(navigator.userAgent)) {
    return;
  }
  const ctx = canvas.getContext("2d");
  if (!ctx) return;

  const palette = readPalette();
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, w, h);

  // Base chalk/carbon track fill
  ctx.fillStyle = palette.bg;
  ctx.fillRect(0, 0, w, h);

  // Subtle vertical lane rule separating severity (left) and search hits (right)
  const splitX = Math.round(w * 0.62) + 0.5;
  ctx.strokeStyle = palette.laneRule;
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.moveTo(splitX, 0);
  ctx.lineTo(splitX, h);
  ctx.stroke();

  const list = props.entries;
  const total = list.length;
  if (total === 0) {
    bucketHits = [];
    lastBucketCount = 0;
    return;
  }

  const bucketStep = 2;
  const bucketCount = Math.max(1, Math.floor(h / bucketStep));
  const hits: BucketHit[] = Array.from({ length: bucketCount }, () => ({
    errorIndex: -1,
    warnIndex: -1,
    matchIndex: -1,
    sampleIndex: -1,
  }));

  const matches = props.matchSet;
  const scale = bucketCount / total;

  for (let i = 0; i < total; i++) {
    const b = Math.min(bucketCount - 1, Math.floor(i * scale));
    const slot = hits[b];
    if (slot.sampleIndex === -1) slot.sampleIndex = i;
    const lvl = list[i].level;
    if (isErrorLevel(lvl)) {
      slot.errorIndex = i;
    } else if (lvl === "warn" && slot.warnIndex === -1) {
      slot.warnIndex = i;
    }
    if (matches && matches.has(i) && slot.matchIndex === -1) {
      slot.matchIndex = i;
    }
  }
  bucketHits = hits;
  lastBucketCount = bucketCount;

  const sevMaxW = Math.max(6, Math.floor(w * 0.52));
  const warnW = Math.max(4, Math.floor(sevMaxW * 0.65));
  const matchX = Math.ceil(splitX + 2);
  const matchW = Math.max(4, w - matchX - 2);

  // Pass 1: subtle density & warn ticks
  for (let b = 0; b < bucketCount; b++) {
    const slot = hits[b];
    if (slot.sampleIndex === -1) continue;
    const y = b * bucketStep;
    if (slot.errorIndex === -1 && slot.warnIndex === -1) {
      ctx.fillStyle = palette.density;
      ctx.fillRect(3, y, 3, 1);
    }
    if (slot.warnIndex !== -1 && slot.errorIndex === -1) {
      ctx.fillStyle = palette.warn;
      ctx.fillRect(3, y, warnW, 2);
    }
  }

  // Pass 2: error ticks (drawn above warn so errors never get obscured)
  ctx.fillStyle = palette.error;
  for (let b = 0; b < bucketCount; b++) {
    if (hits[b].errorIndex !== -1) {
      ctx.fillRect(2, b * bucketStep, sevMaxW, 2);
    }
  }

  // Pass 3: search match ticks on the right lane
  if (matches && matches.size > 0) {
    ctx.fillStyle = palette.match;
    for (let b = 0; b < bucketCount; b++) {
      if (hits[b].matchIndex !== -1) {
        ctx.fillRect(matchX, b * bucketStep, matchW, 2);
      }
    }
  }

  // Viewport lens (minimum 18px height so always easy to grab at 50k lines)
  const rawStart = Math.max(0, Math.min(1, props.viewportStartRatio));
  const rawEnd = Math.max(rawStart, Math.min(1, props.viewportEndRatio));
  const lensHeight = Math.max(18, Math.round((rawEnd - rawStart) * h));
  const maxLensTop = Math.max(0, h - lensHeight);
  const lensTop = Math.min(maxLensTop, Math.round(rawStart * h));

  ctx.fillStyle = palette.lensFill;
  ctx.fillRect(1, lensTop, w - 2, lensHeight);
  ctx.strokeStyle = palette.borderStrong;
  ctx.lineWidth = 1.5;
  ctx.strokeRect(1.25, lensTop + 0.75, w - 2.5, Math.max(2, lensHeight - 1.5));

  // Active target pointer (focused row, active match, or active error jump)
  const pointerRow =
    props.activeMatchRow >= 0
      ? props.activeMatchRow
      : props.activeErrorRow >= 0
        ? props.activeErrorRow
        : props.focusedRow;
  if (pointerRow >= 0 && pointerRow < total) {
    const py = Math.max(
      1,
      Math.min(h - 2, Math.round(((pointerRow + 0.5) / total) * h)),
    );
    ctx.fillStyle = palette.accent;
    ctx.fillRect(0, py - 1, w, 2);
    ctx.fillStyle = palette.ink;
    ctx.fillRect(0, py - 2, 3, 4);
  }

  // Hover crosshair hairline
  if (hoverY.value !== null && !dragging.value) {
    const hy = Math.round(hoverY.value) + 0.5;
    ctx.strokeStyle = palette.hoverLine;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(0, hy);
    ctx.lineTo(w, hy);
    ctx.stroke();
  }
}

function resolveIndexAtY(clientY: number): { ratio: number; localY: number; rowIndex: number } {
  const el = railEl.value;
  if (!el || props.entries.length === 0) {
    return { ratio: 0, localY: 0, rowIndex: -1 };
  }
  const rect = el.getBoundingClientRect();
  const localY = Math.max(0, Math.min(rect.height, clientY - rect.top));
  const ratio = rect.height > 0 ? localY / rect.height : 0;

  // Prefer nearest error/match/warn within a 2-bucket radius for click/hover precision
  if (lastBucketCount > 0 && bucketHits.length === lastBucketCount) {
    const b = Math.min(
      lastBucketCount - 1,
      Math.max(0, Math.floor(ratio * lastBucketCount)),
    );
    const candidates = [b, b - 1, b + 1].filter(
      (idx) => idx >= 0 && idx < lastBucketCount,
    );
    for (const c of candidates) {
      if (bucketHits[c].matchIndex !== -1) {
        return { ratio, localY, rowIndex: bucketHits[c].matchIndex };
      }
    }
    for (const c of candidates) {
      if (bucketHits[c].errorIndex !== -1) {
        return { ratio, localY, rowIndex: bucketHits[c].errorIndex };
      }
    }
    for (const c of candidates) {
      if (bucketHits[c].warnIndex !== -1) {
        return { ratio, localY, rowIndex: bucketHits[c].warnIndex };
      }
    }
  }

  const rowIndex = Math.min(
    props.entries.length - 1,
    Math.max(0, Math.floor(ratio * props.entries.length)),
  );
  return { ratio, localY, rowIndex };
}

function onPointerDown(event: PointerEvent): void {
  if (event.button !== 0 || !props.entries.length) return;
  const el = railEl.value;
  if (!el) return;
  dragging.value = true;
  el.setPointerCapture?.(event.pointerId);
  const { ratio, localY, rowIndex } = resolveIndexAtY(event.clientY);
  hoverY.value = localY;
  hoverIndex.value = rowIndex;
  // On initial press: if pointer hit a distinct error/match tick, jump directly to it; otherwise seek smoothly
  if (
    rowIndex >= 0 &&
    (isErrorLevel(props.entries[rowIndex].level) || props.matchSet?.has(rowIndex))
  ) {
    emit("jumpRow", rowIndex);
  } else {
    emit("seekRatio", ratio);
  }
  scheduleDraw();
}

function onPointerMove(event: PointerEvent): void {
  if (!props.entries.length) return;
  const { ratio, localY, rowIndex } = resolveIndexAtY(event.clientY);
  hoverY.value = localY;
  hoverIndex.value = rowIndex;
  if (dragging.value) {
    emit("seekRatio", ratio);
  }
  scheduleDraw();
}

function onPointerUp(event: PointerEvent): void {
  if (!dragging.value) return;
  dragging.value = false;
  railEl.value?.releasePointerCapture?.(event.pointerId);
  scheduleDraw();
}

function onPointerLeave(): void {
  if (dragging.value) return;
  hoverY.value = null;
  hoverIndex.value = -1;
  scheduleDraw();
}

function onKeydown(event: KeyboardEvent): void {
  if (!props.entries.length) return;
  const step = Math.max(1, Math.round(props.entries.length * 0.02));
  const page = Math.max(5, Math.round(props.entries.length * 0.1));
  const current = Math.floor(props.viewportStartRatio * props.entries.length);
  let target: number | null = null;
  if (event.key === "ArrowDown") target = Math.min(props.entries.length - 1, current + step);
  else if (event.key === "ArrowUp") target = Math.max(0, current - step);
  else if (event.key === "PageDown") target = Math.min(props.entries.length - 1, current + page);
  else if (event.key === "PageUp") target = Math.max(0, current - page);
  else if (event.key === "Home") target = 0;
  else if (event.key === "End") target = props.entries.length - 1;
  if (target === null) return;
  event.preventDefault();
  emit("jumpRow", target);
}

watch(
  [
    () => props.entries,
    () => props.entries.length,
    () => props.matchSet,
    () => props.activeMatchRow,
    () => props.activeErrorRow,
    () => props.focusedRow,
    () => props.viewportStartRatio,
    () => props.viewportEndRatio,
  ],
  () => {
    scheduleDraw();
  },
);

onMounted(() => {
  const el = railEl.value;
  if (el && typeof ResizeObserver !== "undefined") {
    resizeObserver = new ResizeObserver((entries) => {
      const box = entries[0]?.contentRect;
      if (!box) return;
      railWidth.value = box.width || 28;
      railHeight.value = box.height || 320;
      scheduleDraw();
    });
    resizeObserver.observe(el);
  }
  if (typeof MutationObserver !== "undefined") {
    themeObserver = new MutationObserver(() => scheduleDraw());
    themeObserver.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ["data-theme"],
    });
  }
  document.addEventListener("visibilitychange", scheduleDraw);
  scheduleDraw();
});

onBeforeUnmount(() => {
  if (rafId) window.cancelAnimationFrame(rafId);
  resizeObserver?.disconnect();
  themeObserver?.disconnect();
  document.removeEventListener("visibilitychange", scheduleDraw);
});
</script>

<template>
  <div
    ref="railEl"
    class="radar-rail"
    :class="{ 'is-dragging': dragging, 'is-empty': !entries.length }"
    role="slider"
    tabindex="0"
    aria-orientation="vertical"
    aria-label="日志严重度与搜索命中缩略导航轨"
    :aria-valuemin="0"
    :aria-valuemax="100"
    :aria-valuenow="ariaValueNow"
    :aria-valuetext="ariaValueText"
    @pointerdown="onPointerDown"
    @pointermove="onPointerMove"
    @pointerup="onPointerUp"
    @pointercancel="onPointerUp"
    @pointerleave="onPointerLeave"
    @keydown="onKeydown"
  >
    <canvas ref="canvasEl" class="radar-canvas" aria-hidden="true" />

    <div
      v-if="hoveredEntry && hoverY !== null"
      class="radar-readout"
      :style="{ top: tooltipTop + 'px' }"
      aria-hidden="true"
    >
      <div class="readout-head mono">
        <span class="readout-line">#{{ hoverIndex + 1 }}</span>
        <span class="readout-time">{{ formatTime(hoveredEntry.time) }}</span>
        <span
          class="readout-level"
          :class="'lvl-' + hoveredEntry.level"
        >{{ levelLabel(hoveredEntry.level) }}</span>
        <span
          v-if="matchSet?.has(hoverIndex)"
          class="readout-match"
        >命中</span>
      </div>
      <div class="readout-text mono ellipsis">{{ hoveredEntry.text }}</div>
    </div>
  </div>
</template>

<style scoped>
.radar-rail {
  position: relative;
  flex: none;
  width: 28px;
  height: 100%;
  border-left: 1.5px solid var(--border);
  background: var(--bg-soft);
  cursor: ns-resize;
  user-select: none;
  touch-action: none;
  contain: layout style;
}

.radar-rail.is-empty {
  cursor: default;
}

.radar-rail:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}

.radar-canvas {
  display: block;
  width: 100%;
  height: 100%;
}

.radar-readout {
  position: absolute;
  right: calc(100% + 8px);
  z-index: 25;
  width: 268px;
  max-width: min(268px, 60vw);
  padding: 7px 9px;
  border: 1.5px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: var(--surface);
  color: var(--text);
  box-shadow: var(--shadow-md);
  pointer-events: none;
}

.readout-head {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  margin-bottom: 3px;
}

.readout-line {
  font-weight: 700;
  color: var(--text);
}

.readout-time {
  color: var(--text-3);
}

.readout-level {
  padding: 0 4px;
  border-radius: 2px;
  font-weight: 700;
  font-size: 10.5px;
  border: 1px solid var(--border);
  background: var(--bg-soft);
  color: var(--text-2);
}

.readout-level.lvl-warn {
  color: var(--warn);
  border-color: var(--warn-border);
  background: var(--warn-soft);
}

.readout-level.lvl-error,
.readout-level.lvl-fatal,
.readout-level.lvl-panic {
  color: var(--error);
  border-color: var(--error-border);
  background: var(--error-soft);
}

.readout-match {
  margin-left: auto;
  padding: 0 5px;
  border-radius: 2px;
  background: var(--log-mark-bg);
  color: var(--log-mark-text);
  font-size: 10.5px;
  font-weight: 700;
}

.readout-text {
  font-size: 11.5px;
  color: var(--text-2);
  line-height: 1.4;
}

@media (max-width: 530px) {
  .radar-rail {
    width: 20px;
  }

  .radar-readout {
    display: none;
  }
}
</style>
