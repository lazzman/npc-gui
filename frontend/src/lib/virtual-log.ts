export interface VirtualLayoutOptions {
  wrap: boolean;
  fixedHeight: number;
  lineHeight: number;
  padY: number;
  cols: number;
}

export interface VisibleSlice {
  start: number;
  end: number;
  topOffset: number;
  totalHeight: number;
}

/**
 * Estimates visual column count for a log string (ASCII = 1, CJK/wide = 2)
 * so wrapped height predictions stay close to measured DOM heights.
 */
export function estimateWrappedHeight(
  text: string,
  cols: number,
  lineHeight: number,
  padY: number,
): number {
  const safeCols = Math.max(12, cols);
  if (!text) return lineHeight + padY;
  let width = 0;
  let lines = 1;
  for (let i = 0; i < text.length; i++) {
    const code = text.charCodeAt(i);
    if (code === 10) {
      lines += 1;
      width = 0;
      continue;
    }
    const charWidth = code > 0xff ? 2 : 1;
    width += charWidth;
    if (width > safeCols) {
      lines += 1;
      width = charWidth;
    }
  }
  return lines * lineHeight + padY;
}

/**
 * Fenwick-tree backed virtual row layout engine supporting 50,000+ rows
 * with O(1) fixed-height mode and O(log N) dynamic wrapped-height measurement.
 */
export class VirtualLogLayout {
  private count = 0;
  private wrap = false;
  private fixedHeight = 23;
  private lineHeight = 20.4;
  private padY = 2;
  private cols = 80;
  private heights = new Float64Array(0);
  private bit = new Float64Array(1);
  private highestPow2 = 1;

  get size(): number {
    return this.count;
  }

  get isWrapped(): boolean {
    return this.wrap;
  }

  reset(texts: readonly string[], options: VirtualLayoutOptions): void {
    this.count = texts.length;
    this.wrap = options.wrap;
    this.fixedHeight = Math.max(16, options.fixedHeight);
    this.lineHeight = Math.max(14, options.lineHeight);
    this.padY = Math.max(0, options.padY);
    this.cols = Math.max(12, Math.floor(options.cols));

    if (!this.wrap || this.count === 0) {
      this.heights = new Float64Array(0);
      this.bit = new Float64Array(1);
      this.highestPow2 = 1;
      return;
    }

    const n = this.count;
    const heights = new Float64Array(n);
    const bit = new Float64Array(n + 1);
    for (let i = 0; i < n; i++) {
      const h = estimateWrappedHeight(
        texts[i],
        this.cols,
        this.lineHeight,
        this.padY,
      );
      heights[i] = h;
      bit[i + 1] = h;
    }
    // Linear-time Fenwick tree construction
    for (let i = 1; i <= n; i++) {
      const parent = i + (i & -i);
      if (parent <= n) {
        bit[parent] += bit[i];
      }
    }
    this.heights = heights;
    this.bit = bit;
    this.highestPow2 = computeHighestPow2(n);
  }

  append(newTexts: readonly string[]): void {
    if (!newTexts.length) return;
    if (!this.wrap) {
      this.count += newTexts.length;
      return;
    }
    const prev = this.count;
    const next = prev + newTexts.length;
    const nextHeights = new Float64Array(next);
    nextHeights.set(this.heights, 0);
    for (let i = 0; i < newTexts.length; i++) {
      nextHeights[prev + i] = estimateWrappedHeight(
        newTexts[i],
        this.cols,
        this.lineHeight,
        this.padY,
      );
    }
    // Rebuild Fenwick tree linearly (O(N), ~0.4ms at 50k rows) while preserving all measured heights
    const bit = new Float64Array(next + 1);
    for (let i = 0; i < next; i++) {
      bit[i + 1] = nextHeights[i];
    }
    for (let i = 1; i <= next; i++) {
      const parent = i + (i & -i);
      if (parent <= next) {
        bit[parent] += bit[i];
      }
    }
    this.count = next;
    this.heights = nextHeights;
    this.bit = bit;
    this.highestPow2 = computeHighestPow2(next);
  }

  getRowHeight(index: number): number {
    if (index < 0 || index >= this.count) return this.fixedHeight;
    if (!this.wrap) return this.fixedHeight;
    return this.heights[index];
  }

  setMeasuredHeight(index: number, measuredHeight: number): number {
    if (!this.wrap || index < 0 || index >= this.count) return 0;
    if (!Number.isFinite(measuredHeight) || measuredHeight <= 0) return 0;
    const prev = this.heights[index];
    const delta = measuredHeight - prev;
    if (Math.abs(delta) < 0.5) return 0;
    this.heights[index] = measuredHeight;
    let i = index + 1;
    const n = this.count;
    while (i <= n) {
      this.bit[i] += delta;
      i += i & -i;
    }
    return delta;
  }

  getOffset(index: number): number {
    if (index <= 0 || this.count === 0) return 0;
    const clamped = Math.min(index, this.count);
    if (!this.wrap) return clamped * this.fixedHeight;
    let sum = 0;
    let i = clamped;
    while (i > 0) {
      sum += this.bit[i];
      i -= i & -i;
    }
    return sum;
  }

  getTotalHeight(): number {
    if (this.count === 0) return 0;
    if (!this.wrap) return this.count * this.fixedHeight;
    return this.getOffset(this.count);
  }

  findIndexAtOffset(offsetY: number): number {
    if (this.count === 0) return 0;
    if (offsetY <= 0) return 0;
    if (!this.wrap) {
      return Math.min(
        this.count - 1,
        Math.max(0, Math.floor(offsetY / this.fixedHeight)),
      );
    }
    // Binary lifting on Fenwick tree: largest idx with prefixSum(idx) <= offsetY
    let idx = 0;
    let acc = 0;
    const n = this.count;
    for (let step = this.highestPow2; step > 0; step >>= 1) {
      const next = idx + step;
      if (next <= n && acc + this.bit[next] <= offsetY) {
        idx = next;
        acc += this.bit[next];
      }
    }
    return Math.min(n - 1, idx);
  }

  getVisibleSlice(
    scrollTop: number,
    viewportHeight: number,
    overscan = 14,
  ): VisibleSlice {
    const totalHeight = this.getTotalHeight();
    if (this.count === 0) {
      return { start: 0, end: 0, topOffset: 0, totalHeight: 0 };
    }
    const safeTop = Math.max(0, scrollTop);
    const safeHeight = Math.max(120, viewportHeight);
    const firstVisible = this.findIndexAtOffset(safeTop);
    const lastVisible = this.findIndexAtOffset(safeTop + safeHeight);
    const start = Math.max(0, firstVisible - overscan);
    const end = Math.min(this.count, lastVisible + overscan + 1);
    const topOffset = this.getOffset(start);
    return { start, end, topOffset, totalHeight };
  }
}

function computeHighestPow2(n: number): number {
  let p = 1;
  while ((p << 1) <= n) p <<= 1;
  return p;
}
