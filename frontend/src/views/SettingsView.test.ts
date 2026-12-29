import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { createPinia } from "pinia";
import { afterEach, describe, expect, it, vi } from "vitest";
import { backend } from "@/lib/backend";
import type { Settings, SettingsSaveResult } from "@/lib/types";
import { useAppStore } from "@/stores/app";
import SettingsView from "./SettingsView.vue";

enableAutoUnmount(afterEach);
afterEach(() => {
  vi.restoreAllMocks();
});

function mountSettings() {
  const pinia = createPinia();
  const app = useAppStore(pinia);
  const wrapper = mount(SettingsView, {
    global: {
      plugins: [pinia],
      stubs: {
        UpdateCard: true,
        NpcCorePanel: true,
        ModalDialog: true,
      },
    },
  });
  return { wrapper, app };
}

describe("SettingsView", () => {
  it("rejects decimal maxLogLines values instead of silently rounding", async () => {
    const { wrapper } = mountSettings();
    const saveSpy = vi.spyOn(backend, "saveSettings");

    const input = wrapper.get<HTMLInputElement>("#set-maxlog");
    await input.setValue("500.5");
    await input.trigger("blur");
    await flushPromises();

    expect(saveSpy).not.toHaveBeenCalled();
    expect(wrapper.text()).toContain("请输入 500 到 50000 之间的整数");
    expect(input.attributes("aria-invalid")).toBe("true");
  });

  it("preserves both changes when two switches are toggled concurrently", async () => {
    const { wrapper, app } = mountSettings();
    const sent: Settings[] = [];
    const resolvers: Array<(res: SettingsSaveResult) => void> = [];

    vi.spyOn(backend, "saveSettings").mockImplementation((next) => {
      sent.push({ ...next });
      return new Promise<SettingsSaveResult>((resolve) => {
        resolvers.push(resolve);
      });
    });

    const switches = wrapper.findAll('[role="switch"]');
    // Toggle autoCheckUpdates (index 0) and logToDisk (index 1) back-to-back.
    await switches[0].trigger("click");
    await switches[1].trigger("click");

    expect(sent).toHaveLength(1);
    expect(sent[0].autoCheckUpdates).toBe(false);
    expect(sent[0].logToDisk).toBe(true);

    resolvers[0]({ settings: { ...sent[0] }, result: { ok: true } });
    await flushPromises();

    expect(sent).toHaveLength(2);
    expect(sent[1].autoCheckUpdates).toBe(false);
    expect(sent[1].logToDisk).toBe(false);

    resolvers[1]({ settings: { ...sent[1] }, result: { ok: true } });
    await flushPromises();

    expect(app.settings.autoCheckUpdates).toBe(false);
    expect(app.settings.logToDisk).toBe(false);
  });
});
