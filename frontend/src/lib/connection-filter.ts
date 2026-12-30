import { activeState } from "./format";
import type { RunState, RuntimeInfo } from "./types";

export const connectionFilters = [
  { key: "all", label: "全部连接" },
  { key: "online", label: "在线" },
  { key: "pending", label: "连接中" },
  { key: "error", label: "异常" },
  { key: "stopped", label: "已停止" },
] as const;

export type ConnectionFilter = (typeof connectionFilters)[number]["key"];

export function connectionFilter(value: unknown): ConnectionFilter {
  return connectionFilters.find(({ key }) => key === value)?.key ?? "all";
}

export function matchesConnectionFilter(
  state: RunState,
  filter: ConnectionFilter,
): boolean {
  switch (filter) {
    case "online":
      return state === "online";
    case "pending":
      return activeState(state) && state !== "online";
    case "error":
      return state === "error";
    case "stopped":
      return !activeState(state) && state !== "error";
    default:
      return true;
  }
}

export function hasActiveProcess(runtime: RuntimeInfo): boolean {
  return activeState(runtime.state) || (runtime.pid ?? 0) > 0;
}

export function isTransitioning(state?: RunState): boolean {
  return state === "starting" || state === "stopping";
}

export function connectionTone(state: RunState): string {
  switch (state) {
    case "online":
      return "dot-online";
    case "error":
      return "dot-error";
    case "stopping":
      return "dot-info";
    default:
      return activeState(state) ? "dot-warn" : "";
  }
}
