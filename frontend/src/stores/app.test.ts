import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createPinia, setActivePinia } from "pinia";
import { backend } from "@/lib/backend";
import { emptyProfile, type Bootstrap, type Settings, type SettingsSaveResult } from "@/lib/types";
import { useAppStore } from "./app";
import { useProfilesStore } from "./profiles";

function makeBootstrap(profileNames: string[]): Bootstrap {
  return {
    app: {
      productName: "NPC GUI",
      version: "1.0.0",
      commit: "abc",
      buildDate: "2026-01-01",
      os: "darwin",
      arch: "arm64",
      updateEnabled: true,
      dataDir: "/tmp/npc-gui",
      repo: "owner/repo",
    },
    settings: {
      autoCheckUpdates: true,
      theme: "system",
      locale: "zh-CN",
      defaultLogLevel: "info",
      maxLogLines: 5000,
      confirmOnQuit: true,
      logToDisk: true,
      launchAtLogin: false,
      trayEnabled: true,
      minimizeToTray: true,
      notifications: true,
    },
    profiles: profileNames.map((name, idx) => ({
      ...emptyProfile(),
      id: `p${idx + 1}`,
      name,
      server: `${name}.example.test:8024`,
      vkey: "fixture",
      connType: "auto",
    })),
    runtimes: [],
    binaryCandidates: [],
    update: { state: "idle", currentVersion: "1.0.0" },
    warnings: [],
    firstRun: false,
  };
}

describe("app store", () => {
  beforeEach(() => {
    setActivePinia(createPinia());
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("coalesces concurrent patchSettings onto the latest saved settings without reverting prior edits", async () => {
    const app = useAppStore();
    const sent: Settings[] = [];
    const resolvers: Array<(res: SettingsSaveResult) => void> = [];

    vi.spyOn(backend, "saveSettings").mockImplementation((next) => {
      sent.push({ ...next });
      return new Promise<SettingsSaveResult>((resolve) => {
        resolvers.push(resolve);
      });
    });

    const p1 = app.patchSettings({ launchAtLogin: true });
    const p2 = app.patchSettings({ notifications: false });
    const p3 = app.patchSettings({ confirmOnQuit: false });

    expect(sent).toHaveLength(1);
    expect(sent[0].launchAtLogin).toBe(true);
    expect(sent[0].notifications).toBe(true);
    expect(app.settingsSaving).toBe(true);

    resolvers[0]({ settings: { ...sent[0] }, result: { ok: true } });
    const r1 = await p1;
    expect(r1.ok).toBe(true);

    expect(sent).toHaveLength(2);
    expect(sent[1].launchAtLogin).toBe(true);
    expect(sent[1].notifications).toBe(false);
    expect(sent[1].confirmOnQuit).toBe(false);

    resolvers[1]({ settings: { ...sent[1] }, result: { ok: true } });
    const [r2, r3] = await Promise.all([p2, p3]);
    expect(r2.ok).toBe(true);
    expect(r3.ok).toBe(true);
    expect(app.settingsSaving).toBe(false);
    expect(app.settings.launchAtLogin).toBe(true);
    expect(app.settings.notifications).toBe(false);
    expect(app.settings.confirmOnQuit).toBe(false);
  });

  it("isolates batch results when the first patch fails and a queued patch succeeds", async () => {
    const app = useAppStore();
    const sent: Settings[] = [];
    const resolvers: Array<(res: SettingsSaveResult) => void> = [];

    vi.spyOn(backend, "saveSettings").mockImplementation((next) => {
      sent.push({ ...next });
      return new Promise<SettingsSaveResult>((resolve) => {
        resolvers.push(resolve);
      });
    });

    const p1 = app.patchSettings({ launchAtLogin: true });
    const p2 = app.patchSettings({ notifications: false });

    resolvers[0]({
      settings: { ...app.settings },
      result: { ok: false, message: "launch agent denied" },
    });
    const r1 = await p1;
    expect(r1).toEqual({ ok: false, message: "launch agent denied" });

    expect(sent).toHaveLength(2);
    expect(sent[1].launchAtLogin).toBe(false);
    expect(sent[1].notifications).toBe(false);

    resolvers[1]({ settings: { ...sent[1] }, result: { ok: true } });
    const r2 = await p2;
    expect(r2.ok).toBe(true);
    expect(app.settings.launchAtLogin).toBe(false);
    expect(app.settings.notifications).toBe(false);
  });

  it("queues a follow-up fetch when refresh is called concurrently", async () => {
    const app = useAppStore();
    const profiles = useProfilesStore();
    const resolvers: Array<(data: Bootstrap) => void> = [];

    const spy = vi.spyOn(backend, "getBootstrap").mockImplementation(
      () =>
        new Promise<Bootstrap>((resolve) => {
          resolvers.push(resolve);
        }),
    );

    const first = app.refresh();
    const second = app.refresh();
    let secondSettled = false;
    void second.then(() => {
      secondSettled = true;
    });

    expect(spy).toHaveBeenCalledTimes(1);
    expect(app.refreshing).toBe(true);

    resolvers[0](makeBootstrap(["stale"]));
    await Promise.resolve();
    await Promise.resolve();

    expect(spy).toHaveBeenCalledTimes(2);
    expect(secondSettled).toBe(false);

    resolvers[1](makeBootstrap(["stale", "fresh"]));
    await Promise.all([first, second]);

    expect(secondSettled).toBe(true);
    expect(app.refreshing).toBe(false);
    expect(profiles.items.map((p) => p.name)).toEqual(["stale", "fresh"]);
  });

  it("keeps activeUpdateProgress synchronized with update:progress events and clears it on state exit", () => {
    const app = useAppStore();
    app.setUpdateState({
      seq: 1,
      state: "downloading",
      currentVersion: "0.1.2",
      progress: { seq: 1, stage: "准备下载", received: 0, total: 1000, percent: 0 },
    });
    expect(app.activeUpdateProgress?.percent).toBe(0);

    app.setUpdateProgress({
      seq: 2,
      stage: "下载更新",
      received: 600,
      total: 1000,
      percent: 60,
      bytesPerSec: 200,
    });
    expect(app.activeUpdateProgress?.percent).toBe(60);
    expect(app.update.progress?.received).toBe(600);
    expect(app.activeUpdateProgress?.bytesPerSec).toBe(200);

    // Out-of-order older snapshot must not regress progress or state.
    app.setUpdateState({
      seq: 1,
      state: "downloading",
      currentVersion: "0.1.2",
      progress: { seq: 1, stage: "准备下载", received: 0, total: 1000, percent: 0 },
    });
    expect(app.activeUpdateProgress?.percent).toBe(60);

    app.setUpdateState({
      seq: 3,
      state: "ready",
      currentVersion: "0.1.2",
      stagedVersion: "0.1.3",
    });
    expect(app.activeUpdateProgress).toBeNull();

    // Older downloading snapshot arriving after ready must be ignored.
    app.setUpdateState({
      seq: 2,
      state: "downloading",
      currentVersion: "0.1.2",
      progress: { seq: 2, stage: "下载更新", received: 600, total: 1000, percent: 60 },
    });
    expect(app.update.state).toBe("ready");

    // Progress event arriving while not downloading must be ignored and not advance seq.
    app.setUpdateProgress({
      seq: 99,
      stage: "下载更新",
      received: 900,
      total: 1000,
      percent: 90,
    });
    expect(app.activeUpdateProgress).toBeNull();
    expect(app.update.state).toBe("ready");

    // A state event with seq=4 must still be accepted because seq=99 was ignored.
    app.setUpdateState({
      seq: 4,
      state: "idle",
      currentVersion: "0.1.3",
      canDownload: false,
    });
    expect(app.update.state).toBe("idle");
    expect(app.canDownloadUpdate).toBe(false);
  });

  it("triggers onNeedsStop only on busy_profiles code in applyUpdate", async () => {
    const app = useAppStore();
    const onNeedsStop = vi.fn();
    vi.spyOn(backend, "applyAppUpdate").mockResolvedValue({
      ok: false,
      code: "busy_profiles",
      message: "请先停止所有连接再更新",
    });

    const ok = await app.applyUpdate(false, onNeedsStop);
    expect(ok).toBe(false);
    expect(onNeedsStop).toHaveBeenCalledTimes(1);
  });

  it("displays one-time toast when bootstrap carries lastUpdateResult", async () => {
    const app = useAppStore();
    const boot = makeBootstrap(["hq"]);
    boot.lastUpdateResult = { ok: true, message: "客户端已更新至 v0.1.3" };
    vi.spyOn(backend, "getBootstrap").mockResolvedValue(boot);
    vi.spyOn(backend, "getAllRecentLogs").mockResolvedValue([]);

    await app.load();
    expect(app.toasts.some((t) => t.level === "success" && t.message === "客户端已更新至 v0.1.3")).toBe(true);
  });
});
