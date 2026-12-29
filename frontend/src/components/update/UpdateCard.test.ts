import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { createPinia } from "pinia";
import { afterEach, describe, expect, it, vi } from "vitest";
import { backend } from "@/lib/backend";
import { useAppStore } from "@/stores/app";
import UpdateCard from "./UpdateCard.vue";

enableAutoUnmount(afterEach);
afterEach(() => {
  vi.restoreAllMocks();
});

function mountCard() {
  const pinia = createPinia();
  const app = useAppStore(pinia);
  app.appInfo = {
    productName: "NPC 客户端",
    version: "0.1.2",
    commit: "abc1234",
    buildDate: "2026-12-29T00:00:00Z",
    repo: "lazzman/npc-gui",
    os: "darwin",
    arch: "arm64",
    updateEnabled: true,
    dataDir: "/tmp/npc-gui",
  };
  const wrapper = mount(UpdateCard, {
    global: {
      plugins: [pinia],
      stubs: {
        ModalDialog: true,
      },
    },
  });
  return { wrapper, app };
}

describe("UpdateCard", () => {
  it("renders live download progress, speed, ETA, and switches to indeterminate on verify/extract", async () => {
    const { wrapper, app } = mountCard();

    app.setUpdateState({
      state: "downloading",
      currentVersion: "0.1.2",
      latest: {
        version: "0.1.3",
        tag: "v0.1.3",
        assetName: "npc-gui_0.1.3_darwin_arm64.app.zip",
        assetSize: 20_000_000,
        downloadUrl: "https://example.invalid/asset.zip",
        sha256: "a".repeat(64),
      },
      progress: {
        stage: "准备下载",
        received: 0,
        total: 0,
        percent: 0,
      },
    });
    await flushPromises();

    // Subsequent update:progress events must override the initial 0% state.progress.
    app.setUpdateProgress({
      stage: "下载更新",
      received: 10_000_000,
      total: 20_000_000,
      percent: 50,
      bytesPerSec: 2_500_000,
    });
    await flushPromises();

    const progressEl = wrapper.get("progress");
    expect(progressEl.attributes("value")).toBe("50");
    expect(wrapper.text()).toContain("50%");
    expect(wrapper.text()).toContain("2.4 MB/s");
    expect(wrapper.text()).toContain("剩余 4 秒");

    // Verify stage transitions to indeterminate progress bar and step 2 active.
    app.setUpdateProgress({
      stage: "校验 SHA-256",
      received: 0,
      total: 0,
      percent: 0,
      bytesPerSec: 0,
    });
    await flushPromises();

    expect(wrapper.find("progress").exists()).toBe(false);
    expect(wrapper.get('[role="progressbar"]').classes()).toContain("is-indeterminate");
    expect(wrapper.text()).toContain("校验中");

    // Canceling during verify stage must preserve step 2 instead of regressing to step 1.
    app.setUpdateProgress({
      stage: "正在取消",
      received: 0,
      total: 0,
      percent: 0,
      bytesPerSec: 0,
    });
    await flushPromises();
    const steps = wrapper.findAll(".stage-step");
    expect(steps[0].classes()).toContain("is-done");
    expect(steps[1].classes()).toContain("is-active");
  });

  it("falls back to manual GitHub download when current platform asset is missing", async () => {
    const { wrapper, app } = mountCard();

    app.setUpdateState({
      state: "available",
      currentVersion: "0.1.2",
      latest: {
        version: "0.1.3",
        tag: "v0.1.3",
        name: "v0.1.3",
        notes: "### 更新内容\n- 自动发布",
        releaseUrl: "https://github.com/lazzman/npc-gui/releases/tag/v0.1.3",
      },
    });
    await flushPromises();

    expect(wrapper.text()).toContain("尚未包含 darwin/arm64 平台的安装包");
    expect(wrapper.text()).toContain("前往 GitHub 下载");
    expect(wrapper.text()).not.toContain("下载并准备更新");
  });

  it("offers direct retry download from error state when latest asset is known", async () => {
    const { wrapper, app } = mountCard();
    const downloadSpy = vi
      .spyOn(backend, "downloadAppUpdate")
      .mockResolvedValue({
        state: { state: "ready", currentVersion: "0.1.2", stagedVersion: "0.1.3" },
        result: { ok: true },
      });

    app.setUpdateState({
      state: "error",
      currentVersion: "0.1.2",
      error: "下载中断：EOF",
      latest: {
        version: "0.1.3",
        tag: "v0.1.3",
        assetName: "npc-gui_0.1.3_darwin_arm64.app.zip",
        assetSize: 18_000_000,
        downloadUrl: "https://example.invalid/asset.zip",
        sha256: "b".repeat(64),
      },
    });
    await flushPromises();

    const retryBtn = wrapper
      .findAll("button")
      .find((b) => b.text().includes("重试下载"));
    expect(retryBtn).toBeTruthy();
    await retryBtn!.trigger("click");
    await flushPromises();

    expect(downloadSpy).toHaveBeenCalledTimes(1);
    expect(app.update.state).toBe("ready");
    expect(wrapper.text()).toContain("SHA-256 已校验");
  });

  it("disables in-app download when sha256 is malformed and hides retry when latest is not newer", async () => {
    const { wrapper, app } = mountCard();

    app.setUpdateState({
      state: "available",
      currentVersion: "0.1.2",
      latest: {
        version: "0.1.3",
        tag: "v0.1.3",
        assetName: "npc-gui_0.1.3_darwin_arm64.app.zip",
        assetSize: 18_000_000,
        downloadUrl: "https://example.invalid/asset.zip",
        sha256: "not-a-valid-sha256",
      },
    });
    await flushPromises();

    expect(wrapper.text()).toContain("缺少有效的 SHA-256 校验摘要");
    expect(wrapper.text()).toContain("当前平台需手动下载");
    expect(wrapper.text()).not.toContain("下载并准备更新");

    app.setUpdateState({
      state: "error",
      currentVersion: "0.1.2",
      error: "network error",
      latest: {
        version: "0.1.2",
        tag: "v0.1.2",
        assetName: "npc-gui_0.1.2_darwin_arm64.app.zip",
        assetSize: 18_000_000,
        downloadUrl: "https://example.invalid/asset.zip",
        sha256: "a".repeat(64),
      },
    });
    await flushPromises();

    expect(wrapper.text()).not.toContain("重试下载");
  });

  it("shows 下载中 for unknown total bytes and disables cancel button while canceling", async () => {
    const { wrapper, app } = mountCard();

    app.setUpdateState({
      state: "downloading",
      currentVersion: "0.1.2",
      progress: {
        stage: "下载更新",
        received: 2_097_152,
        total: 0,
        percent: 0,
        bytesPerSec: 1_048_576,
      },
    });
    await flushPromises();

    expect(wrapper.text()).toContain("下载中");
    expect(wrapper.text()).not.toContain("连接中");
    expect(wrapper.text()).toContain("已下载 2.0 MB");

    app.setUpdateState({
      state: "downloading",
      currentVersion: "0.1.2",
      canceling: true,
      progress: {
        stage: "正在取消",
        received: 0,
        total: 0,
        percent: 0,
      },
    });
    await flushPromises();

    const cancelBtn = wrapper
      .findAll("button")
      .find((b) => b.text().includes("正在取消"));
    expect(cancelBtn).toBeTruthy();
    expect(cancelBtn!.attributes("disabled")).toBeDefined();
  });
});
