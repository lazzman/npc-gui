import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { createPinia } from "pinia";
import { createMemoryHistory, createRouter } from "vue-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { backend } from "@/lib/backend";
import { emptyProfile, type LogEntry, type OperationResult } from "@/lib/types";
import { useAppStore } from "@/stores/app";
import { useLogsStore } from "@/stores/logs";
import { useProfilesStore } from "@/stores/profiles";
import { useRuntimesStore } from "@/stores/runtimes";
import LogsView from "./LogsView.vue";

enableAutoUnmount(afterEach);
afterEach(() => {
  vi.restoreAllMocks();
});

async function mountLogsView(entries: LogEntry[] = [], stubConsole = true) {
  const pinia = createPinia();
  const app = useAppStore(pinia);
  const profiles = useProfilesStore(pinia);
  const runtimes = useRuntimesStore(pinia);
  const logs = useLogsStore(pinia);
  app.settings.maxLogLines = Math.max(5000, entries.length);
  profiles.setAll([
    {
      ...emptyProfile(),
      id: "p1",
      name: "主通道",
      server: "nps.example.test:8024",
      vkey: "fixture",
    },
  ]);

  vi.spyOn(backend, "getLogs").mockResolvedValue({
    profileId: "p1",
    entries,
    lastSeq: entries.length ? entries[entries.length - 1].seq : 0,
    truncated: false,
  });

  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/logs", name: "logs", component: LogsView },
      {
        path: "/profiles",
        name: "profiles",
        component: { template: "<div/>" },
      },
    ],
  });
  await router.push("/logs?profile=p1");
  await router.isReady();

  const wrapper = mount(LogsView, {
    global: {
      plugins: [pinia, router],
      stubs: stubConsole ? { LogConsole: true } : undefined,
    },
  });
  await flushPromises();
  return { wrapper, runtimes, logs };
}

describe("LogsView restart concurrency lock", () => {
  it("keeps the restart action unavailable until the process transition finishes", async () => {
    const { wrapper, runtimes } = await mountLogsView();
    const restart = vi.spyOn(backend, "restartProfile");
    const runtime = { profileId: "p1", reconnects: 0, pendingRestart: false };
    for (const state of ["starting", "stopping"] as const) {
      runtimes.upsert({ ...runtime, state });
      await flushPromises();
      const button = wrapper.findAll(".page-actions button")[1];
      expect(button.attributes("disabled")).toBeDefined();
      await button.trigger("click");
    }
    expect(restart).not.toHaveBeenCalled();
  });

  it("deduplicates concurrent restart clicks via runtimes busy lock and releases on completion", async () => {
    const { wrapper, runtimes } = await mountLogsView();
    let resolveRestart!: (res: OperationResult) => void;
    const restartSpy = vi.spyOn(backend, "restartProfile").mockImplementation(
      () =>
        new Promise<OperationResult>((resolve) => {
          resolveRestart = resolve;
        }),
    );

    const restartBtn = wrapper
      .findAll(".page-actions button")
      .find((btn) => btn.text().includes("重启"));
    expect(restartBtn).toBeDefined();

    await restartBtn!.trigger("click");
    expect(runtimes.isBusy("p1")).toBe(true);
    expect(restartBtn!.attributes("disabled")).toBeDefined();

    // A second click while in flight must be ignored.
    await restartBtn!.trigger("click");
    expect(restartSpy).toHaveBeenCalledTimes(1);

    resolveRestart({ ok: true });
    await flushPromises();

    expect(runtimes.isBusy("p1")).toBe(false);
    expect(restartBtn!.attributes("disabled")).toBeUndefined();
  });
});

describe("LogsView virtualized search, regex, and jump controls", () => {
  it("renders over 3,000 lines without truncation and keeps DOM virtualized", async () => {
    const bulk: LogEntry[] = Array.from({ length: 4200 }, (_, i) => ({
      profileId: "p1",
      seq: i + 1,
      time: 1700000000000 + i * 1000,
      level: i % 1000 === 500 ? "error" : "info",
      text: i % 1000 === 500 ? `dial tcp timeout #${i}` : `keepalive ack #${i}`,
    }));
    const { wrapper } = await mountLogsView(bulk, false);

    expect(wrapper.text()).toContain("4,200 / 4,200 行");
    expect(wrapper.text()).not.toContain("仅渲染最后 3000 行");
    // Virtualization keeps mounted DOM rows tiny even with 4,200 buffered entries
    const renderedRows = wrapper.findAll(".log-line");
    expect(renderedRows.length).toBeGreaterThan(0);
    expect(renderedRows.length).toBeLessThan(120);
  });

  it("supports regex search, IME-safe Enter match navigation, filter toggle, and error jumping", async () => {
    const sample: LogEntry[] = [
      { profileId: "p1", seq: 1, time: 1000, level: "info", text: "boot ok" },
      {
        profileId: "p1",
        seq: 2,
        time: 2000,
        level: "warn",
        text: "Retry #1 Timeout",
      },
      {
        profileId: "p1",
        seq: 3,
        time: 3000,
        level: "error",
        text: "dial tcp timeout",
      },
      {
        profileId: "p1",
        seq: 4,
        time: 4000,
        level: "info",
        text: "reconnected",
      },
      {
        profileId: "p1",
        seq: 5,
        time: 5000,
        level: "error",
        text: "auth rejected",
      },
    ];
    const { wrapper } = await mountLogsView(sample, false);

    const searchInput = wrapper.find(".search-input");
    await searchInput.setValue("timeout");
    expect(wrapper.find(".match-count").text()).toBe("2 命中");
    // Context preserved by default (all 5 rows remain visible)
    expect(wrapper.find(".foot-metrics").text()).toContain("5 / 5 行");

    // IME composing Enter must NOT step match cursor
    await searchInput.trigger("keydown", { key: "Enter", isComposing: true });
    expect(wrapper.find(".match-count").text()).toBe("2 命中");

    // Non-composing Enter steps to first match, second Enter to second match
    await searchInput.trigger("keydown", { key: "Enter" });
    expect(wrapper.find(".match-count").text()).toBe("1 / 2");
    await searchInput.trigger("keydown", { key: "Enter" });
    expect(wrapper.find(".match-count").text()).toBe("2 / 2");

    // Toggle case-sensitive (Aa): only lowercase "timeout" matches
    const aaBtn = wrapper.findAll(".flag-btn").find((b) => b.text() === "Aa")!;
    await aaBtn.trigger("click");
    expect(wrapper.find(".match-count").text()).toBe("1 命中");

    // Toggle filter-matches-only ("仅命中"): displays only 1 matching row
    const filterBtn = wrapper.find(".flag-filter");
    await filterBtn.trigger("click");
    expect(wrapper.find(".foot-metrics").text()).toContain("1 / 5 行");
    await filterBtn.trigger("click");

    // Invalid regex displays inline alert without throwing
    const regexBtn = wrapper
      .findAll(".flag-btn")
      .find((b) => b.text() === ".*")!;
    await regexBtn.trigger("click");
    await searchInput.setValue("[invalid");
    expect(wrapper.find(".regex-error-tip").exists()).toBe(true);

    // Clear search and click one-click error jump button (follow is paused after Enter jump -> starts at 1/2)
    await searchInput.setValue("");
    const errBtn = wrapper.find(".is-error-jump");
    expect(errBtn.exists()).toBe(true);
    expect(errBtn.text()).toContain("2");
    await errBtn.trigger("click");
    expect(errBtn.text()).toContain("错误 1/2");
    await errBtn.trigger("click");
    expect(errBtn.text()).toContain("错误 2/2");
  });
});
