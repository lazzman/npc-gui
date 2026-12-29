import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { createPinia } from "pinia";
import { createMemoryHistory, createRouter } from "vue-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { backend } from "@/lib/backend";
import {
  emptyProfile,
  type ImportPreview,
  type ProfilesSaveResult,
} from "@/lib/types";
import { useAppStore } from "@/stores/app";
import ProfilesView from "@/views/ProfilesView.vue";
import CommandFill from "./CommandFill.vue";
import CommandImport from "./CommandImport.vue";
import ImportCommandDialog from "./ImportCommandDialog.vue";

enableAutoUnmount(afterEach);
afterEach(() => {
  vi.restoreAllMocks();
  vi.useRealTimers();
});

function parsed(name: string): ImportPreview {
  const profile = {
    ...emptyProfile(),
    name,
    server: name + ".example.test:8024",
    connType: "auto",
    vkey: "demo",
  };
  return {
    candidates: [{ profile, selected: true }],
    errors: [],
    warnings: [],
  };
}

describe("command review", () => {
  it.each(["success", "failure"])(
    "ignores a stale parse %s after source edits",
    async (outcome) => {
      const wrapper = mount(CommandImport, {
        global: { plugins: [createPinia()] },
      });
      let resolve!: (result: ImportPreview) => void;
      let reject!: (error: Error) => void;
      const pending = new Promise<ImportPreview>((done, fail) => {
        resolve = done;
        reject = fail;
      });
      const parse = vi
        .spyOn(backend, "importCommand")
        .mockReturnValueOnce(pending)
        .mockResolvedValueOnce(parsed("new"));
      const source = wrapper.get("textarea");
      await source.setValue("old");
      await wrapper.get(".parse-row button").trigger("click");
      await source.setValue("new");
      if (outcome === "failure") reject(new Error("obsolete"));
      else resolve(parsed("old"));
      await flushPromises();
      expect(wrapper.find("[role=alert]").exists()).toBe(false);
      expect(wrapper.find(".commit-row").exists()).toBe(false);
      await wrapper.get(".parse-row button").trigger("click");
      await flushPromises();
      expect(wrapper.get("legend").text()).toBe("new");
      await wrapper.get(".command-import > .source-toggle").trigger("click");
      expect(
        wrapper.get(".parse-row button").attributes("disabled"),
      ).toBeDefined();
      await wrapper.get("textarea").setValue("third");
      expect(wrapper.find(".commit-row").exists()).toBe(false);
      expect(parse).toHaveBeenCalledTimes(2);
    },
  );

  it("locks the dashboard dialog until a reviewed submission finishes", async () => {
    const wrapper = mount(ImportCommandDialog, {
      props: { open: true },
      global: { plugins: [createPinia()], stubs: { teleport: true } },
    });
    const result = parsed("reviewed");
    vi.spyOn(backend, "importCommand").mockResolvedValue(result);
    let finish!: (result: ProfilesSaveResult) => void;
    const commit = vi.spyOn(backend, "commitImport").mockReturnValue(
      new Promise((done) => {
        finish = done;
      }),
    );
    await wrapper.get("#import-command").setValue("fixture");
    await wrapper.get(".import-actions button").trigger("click");
    await flushPromises();
    expect(wrapper.find("textarea").exists()).toBe(false);
    await wrapper.get(".modal-foot .btn-primary").trigger("click");
    await wrapper.get(".modal-close").trigger("click");
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));
    expect(wrapper.emitted("close")).toBeUndefined();
    expect(
      wrapper.get(".candidate-selection input").attributes("disabled"),
    ).toBeDefined();
    expect(commit).toHaveBeenCalledOnce();
    finish({
      profiles: [{ ...result.candidates[0].profile, id: "saved" }],
      result: { ok: true },
    });
    await flushPromises();
    expect(wrapper.emitted("imported")).toEqual([["saved"]]);
    expect(wrapper.emitted("close")).toHaveLength(1);
  });
});

describe("quick fill", () => {
  it("keeps only the latest pasted command when responses arrive in reverse order", async () => {
    vi.useFakeTimers();
    let finish!: (result: ImportPreview) => void;
    const pending = new Promise<ImportPreview>((resolve) => {
      finish = resolve;
    });
    vi.spyOn(backend, "importCommand")
      .mockReturnValueOnce(pending)
      .mockResolvedValueOnce(parsed("new"));
    const wrapper = mount(CommandFill);
    const input = wrapper.get<HTMLInputElement>("input");
    for (const command of ["old", "new"]) {
      await input.trigger("paste", {
        clipboardData: { getData: () => command },
      });
      await vi.advanceTimersByTimeAsync(40);
    }
    finish(parsed("old"));
    await vi.advanceTimersByTimeAsync(0);
    expect(wrapper.emitted("parsed")).toEqual([
      [expect.objectContaining({ name: "new" })],
    ]);
    expect(input.element.value).toBe("");
  });

  it("drops previous credentials and proxy on a second quick fill", async () => {
    const pinia = createPinia();
    useAppStore(pinia).binary = { path: "fixture", managed: false };
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: "/profiles", name: "profiles", component: ProfilesView },
        { path: "/settings", component: { template: "<div/>" } },
      ],
    });
    await router.push("/profiles?new=1");
    await router.isReady();
    const wrapper = mount(ProfilesView, {
      global: { plugins: [pinia, router], stubs: { teleport: true } },
    });
    await flushPromises();
    const first = parsed("first");
    Object.assign(first.candidates[0].profile, {
      admitKey: "old",
      subprotocol: "binary",
      proxyUrl: "socks5://proxy.example.test:1080",
    });
    vi.spyOn(backend, "importCommand")
      .mockResolvedValueOnce(first)
      .mockResolvedValueOnce(parsed("second"));
    const save = vi
      .spyOn(backend, "saveProfile")
      .mockImplementation(async (profile) => ({
        profile: { ...profile, id: "created" },
        pendingRestart: false,
        result: { ok: true },
      }));
    for (const command of ["first", "second"]) {
      await wrapper.get(".command-fill input").setValue(command);
      await wrapper.get(".command-fill button").trigger("click");
      await flushPromises();
    }
    await wrapper.get(".editor-foot .btn-primary").trigger("click");
    expect(save).toHaveBeenCalledWith(
      expect.objectContaining({
        server: "second.example.test:8024",
        admitKey: "",
        subprotocol: "",
        proxyUrl: "",
      }),
    );
  });
});
