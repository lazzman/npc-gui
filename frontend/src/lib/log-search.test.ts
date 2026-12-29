import { describe, expect, it } from "vitest";
import {
  compileLogQuery,
  entryMatchesQuery,
  findTextRanges,
  splitHighlightSegments,
} from "./log-search";
import type { LogEntry } from "./types";

function makeEntry(level: string, text: string, seq = 1): LogEntry {
  return { profileId: "p1", seq, time: 1700000000000 + seq * 1000, level, text };
}

describe("log-search", () => {
  it("handles plain case-insensitive and case-sensitive search ranges", () => {
    const ci = compileLogQuery("timeout", { regex: false, caseSensitive: false });
    expect(ci.active).toBe(true);
    expect(ci.valid).toBe(true);
    expect(findTextRanges("Timeout: dial tcp timeout", ci)).toEqual([
      [0, 7],
      [18, 25],
    ]);

    const cs = compileLogQuery("Timeout", { regex: false, caseSensitive: true });
    expect(findTextRanges("Timeout: dial tcp timeout", cs)).toEqual([[0, 7]]);
  });

  it("supports regex matching and guards against zero-length infinite loops", () => {
    const q = compileLogQuery("dial\\s+tcp|timeout", {
      regex: true,
      caseSensitive: false,
    });
    expect(q.valid).toBe(true);
    expect(findTextRanges("dial tcp 10.0.0.9:9100 i/o timeout", q)).toEqual([
      [0, 8],
      [27, 34],
    ]);

    const zeroWidth = compileLogQuery("(?=a)|^", {
      regex: true,
      caseSensitive: false,
    });
    expect(zeroWidth.valid).toBe(true);
    expect(findTextRanges("abc", zeroWidth)).toEqual([]);
  });

  it("reports invalid regex cleanly without throwing", () => {
    const bad = compileLogQuery("[unclosed", { regex: true, caseSensitive: false });
    expect(bad.active).toBe(true);
    expect(bad.valid).toBe(false);
    expect(bad.error).toContain("正则表达式无效");
    expect(findTextRanges("anything", bad)).toEqual([]);
    expect(entryMatchesQuery(makeEntry("error", "anything"), bad)).toBe(false);
  });

  it("matches log level labels in plain mode and splits highlight segments", () => {
    const q = compileLogQuery("err", { regex: false, caseSensitive: false });
    expect(entryMatchesQuery(makeEntry("error", "connection dropped"), q)).toBe(
      true,
    );
    const segments = splitHighlightSegments("hello timeout world", [[6, 13]]);
    expect(segments).toEqual([
      { text: "hello ", matched: false },
      { text: "timeout", matched: true },
      { text: " world", matched: false },
    ]);
  });
});
