import { describe, expect, it } from "vitest";
import { VirtualLogLayout, estimateWrappedHeight } from "./virtual-log";

describe("VirtualLogLayout", () => {
  it("handles 50,000 rows in fixed-height mode accurately", () => {
    const layout = new VirtualLogLayout();
    const texts = Array.from({ length: 50_000 }, (_, i) => `log line ${i}`);
    layout.reset(texts, {
      wrap: false,
      fixedHeight: 24,
      lineHeight: 20,
      padY: 4,
      cols: 80,
    });

    expect(layout.getTotalHeight()).toBe(50_000 * 24);
    expect(layout.getOffset(1000)).toBe(24_000);
    expect(layout.findIndexAtOffset(24_000)).toBe(1000);
    expect(layout.findIndexAtOffset(24_010)).toBe(1000);

    const slice = layout.getVisibleSlice(24_000, 480, 10);
    expect(slice.start).toBe(990);
    expect(slice.end).toBe(1031);
    expect(slice.topOffset).toBe(990 * 24);
  });

  it("updates prefix offsets in O(log N) when dynamic wrapped heights are measured", () => {
    const layout = new VirtualLogLayout();
    const texts = [
      "short",
      "a".repeat(140),
      "中文字符宽度测试".repeat(12),
      "tail",
    ];
    layout.reset(texts, {
      wrap: true,
      fixedHeight: 23,
      lineHeight: 20,
      padY: 2,
      cols: 50,
    });

    const initialTotal = layout.getTotalHeight();
    const row1Est = layout.getRowHeight(1);
    expect(row1Est).toBeGreaterThan(22);

    // Measure row 1 taller by 18px
    const delta = layout.setMeasuredHeight(1, row1Est + 18);
    expect(delta).toBe(18);
    expect(layout.getTotalHeight()).toBeCloseTo(initialTotal + 18, 5);
    expect(layout.getOffset(2)).toBeCloseTo(
      layout.getRowHeight(0) + layout.getRowHeight(1),
      5,
    );
    expect(layout.findIndexAtOffset(layout.getOffset(2) + 1)).toBe(2);

    // Append preserves previously measured heights
    layout.append(["appended line"]);
    expect(layout.size).toBe(5);
    expect(layout.getRowHeight(1)).toBeCloseTo(row1Est + 18, 5);
  });

  it("estimates wider heights for CJK and multiline text", () => {
    const single = estimateWrappedHeight("ping ok", 40, 20, 2);
    const wrapped = estimateWrappedHeight("连接超时重连中".repeat(10), 40, 20, 2);
    expect(single).toBe(22);
    expect(wrapped).toBeGreaterThan(single);
  });
});
