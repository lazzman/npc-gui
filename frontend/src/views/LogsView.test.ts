import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { createPinia } from "pinia";
import { createMemoryHistory, createRouter } from "vue-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { backend } from "@/lib/backend";
import { emptyProfile, type OperationResult } from "@/lib/types";
import { useProfilesStore } from "@/stores/profiles";
import { useRuntimesStore } from "@/stores/runtimes";
import LogsView from "./LogsView.vue";

enableAutoUnmount(afterEach);
afterEach(() => {
  vi.restoreAllMocks();
});

async function mountLogsView() {
  const pinia = createPinia();
  const profiles = useProfilesStore(pinia);
  const runtimes = useRuntimesStore(pinia);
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
    entries: [],
    lastSeq: 0,
    truncated: false,
  });

  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/logs", name: "logs", component: LogsView },
      { path: "/profiles", name: "profiles", component: { template: "<div/>" } },
    ],
  });
  await router.push("/logs?profile=p1");
  await router.isReady();

  const wrapper = mount(LogsView, {
    global: {
      plugins: [pinia, router],
      stubs: { LogConsole: true },
    },
  });
  await flushPromises();
  return { wrapper, runtimes };
}

describe("LogsView restart concurrency lock", () => {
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
