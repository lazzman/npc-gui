import { levelLabel } from "./format";
import type { LogEntry } from "./types";

export interface LogSearchOptions {
  regex: boolean;
  caseSensitive: boolean;
}

export interface CompiledLogQuery {
  active: boolean;
  valid: boolean;
  error: string;
  raw: string;
  regex: boolean;
  caseSensitive: boolean;
  needle: string;
  pattern: RegExp | null;
}

export interface HighlightSegment {
  text: string;
  matched: boolean;
}

export function entryKey(entry: LogEntry): string {
  return (entry.profileId || "") + ":" + entry.seq;
}

export function compileLogQuery(
  raw: string,
  options: LogSearchOptions,
): CompiledLogQuery {
  const trimmed = raw.trim();
  if (!trimmed) {
    return {
      active: false,
      valid: true,
      error: "",
      raw: "",
      regex: options.regex,
      caseSensitive: options.caseSensitive,
      needle: "",
      pattern: null,
    };
  }

  if (options.regex) {
    try {
      const flags = options.caseSensitive ? "g" : "gi";
      const pattern = new RegExp(trimmed, flags);
      return {
        active: true,
        valid: true,
        error: "",
        raw: trimmed,
        regex: true,
        caseSensitive: options.caseSensitive,
        needle: trimmed,
        pattern,
      };
    } catch (err) {
      const detail = err instanceof Error ? err.message : "语法错误";
      return {
        active: true,
        valid: false,
        error: "正则表达式无效：" + detail,
        raw: trimmed,
        regex: true,
        caseSensitive: options.caseSensitive,
        needle: "",
        pattern: null,
      };
    }
  }

  return {
    active: true,
    valid: true,
    error: "",
    raw: trimmed,
    regex: false,
    caseSensitive: options.caseSensitive,
    needle: options.caseSensitive ? trimmed : trimmed.toLowerCase(),
    pattern: null,
  };
}

export function findTextRanges(
  text: string,
  query: CompiledLogQuery | null | undefined,
  maxMatches = 64,
): Array<[number, number]> {
  if (!query || !query.active || !query.valid || !text) return [];
  const ranges: Array<[number, number]> = [];

  if (query.regex && query.pattern) {
    const re = new RegExp(query.pattern.source, query.pattern.flags);
    let match: RegExpExecArray | null;
    while ((match = re.exec(text)) !== null) {
      const matched = match[0];
      if (matched.length === 0) {
        if (re.lastIndex >= text.length) break;
        re.lastIndex += 1;
        continue;
      }
      ranges.push([match.index, match.index + matched.length]);
      if (ranges.length >= maxMatches) break;
    }
    return ranges;
  }

  const needle = query.needle;
  if (!needle) return [];
  const haystack = query.caseSensitive ? text : text.toLowerCase();
  let pos = haystack.indexOf(needle);
  while (pos !== -1) {
    ranges.push([pos, pos + needle.length]);
    if (ranges.length >= maxMatches) break;
    pos = haystack.indexOf(needle, pos + needle.length);
  }
  return ranges;
}

export function entryMatchesQuery(
  entry: LogEntry,
  query: CompiledLogQuery | null | undefined,
): boolean {
  if (!query || !query.active || !query.valid) return false;
  if (query.regex && query.pattern) {
    query.pattern.lastIndex = 0;
    return query.pattern.test(entry.text);
  }
  const needle = query.needle;
  if (!needle) return false;
  if (query.caseSensitive) {
    return (
      entry.text.includes(needle) ||
      entry.level.includes(needle) ||
      levelLabel(entry.level).includes(needle)
    );
  }
  return (
    entry.text.toLowerCase().includes(needle) ||
    entry.level.toLowerCase().includes(needle) ||
    levelLabel(entry.level).toLowerCase().includes(needle)
  );
}

export function splitHighlightSegments(
  text: string,
  ranges: Array<[number, number]>,
): HighlightSegment[] {
  if (!ranges.length) return [{ text, matched: false }];
  const out: HighlightSegment[] = [];
  let cursor = 0;
  for (const [start, end] of ranges) {
    if (start > cursor) {
      out.push({ text: text.slice(cursor, start), matched: false });
    }
    if (end > start) {
      out.push({ text: text.slice(start, end), matched: true });
    }
    cursor = Math.max(cursor, end);
  }
  if (cursor < text.length) {
    out.push({ text: text.slice(cursor), matched: false });
  }
  return out;
}
