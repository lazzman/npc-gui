import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { createPinia } from "pinia";
import { createMemoryHistory, createRouter } from "vue-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { backend } from "@/lib/backend";
import {
  emptyProfile,
  type ConfigPreview,
  type Profile,
  type ProfilesSaveResult,
} from "@/lib/types";
import { useProfilesStore } from "@/stores/profiles";
import { useRuntimesStore } from "@/stores/runtimes";
import ProfilesView from "./ProfilesView.vue";

enableAutoUnmount(afterEach);
afterEach(() => {
  vi.restoreAllMocks();
});

function profile(id: string): Profile {
  return {
    ...emptyProfile(),
    id,
    name: id,
    server: id + ".example.test:8024",
    vkey: "fixture",
    connType: "auto",
  };
}

async function renderProfiles(items: Profile[] = [], path = "/profiles") {
  const pinia = createPinia();
  const profiles = useProfilesStore(pinia);
  profiles.setAll(items);
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/profiles", name: "profiles", component: ProfilesView },
      { path: "/settings", component: { template: "<div/>" } },
    ],
  });
  await router.push(path);
  await router.isReady();
  const wrapper = mount(ProfilesView, {
    attachTo: document.body,
    global: { plugins: [pinia, router], stubs: { teleport: true } },
  });
  await flushPromises();
  return { wrapper, profiles, router, runtimes: useRuntimesStore(pinia) };
}

function mockPreview(...items: Profile[]) {
  return vi.spyOn(backend, "importCommand").mockResolvedValue({
    candidates: items.map((item) => ({
      profile: { ...item, id: "" },
      selected: true,
    })),
    warnings: [],
    errors: [],
  });
}

describe("profile process state", () => {
  it("preserves unsaved edits when staying on the original after copying", async () => {
    const { wrapper, profiles } = await renderProfiles([profile("office")]);
    vi.spyOn(backend, "duplicateProfile").mockResolvedValue({
      profile: profile("office-copy"),
      pendingRestart: false,
      result: { ok: true },
    });
    await wrapper.get("#pf-name").setValue("编辑中的名称");
    const copy = wrapper
      .findAll(".editor-actions button")
      .find((button) => button.text() === "复制");
    await copy!.trigger("click");
    await flushPromises();
    expect(wrapper.get(".modal-head").text()).toContain("放弃未保存");
    await wrapper.get(".modal-foot .btn-ghost").trigger("click");
    expect(profiles.selectedId).toBe("office");
    expect(profiles.items).toHaveLength(2);
    expect(wrapper.get<HTMLInputElement>("#pf-name").element.value).toBe(
      "编辑中的名称",
    );
  });

  it("distinguishes errors with a live PID from stopped processes and locks transitions", async () => {
    const { wrapper, runtimes } = await renderProfiles([profile("office")]);
    const runtime = {
      profileId: "office",
      pid: 123,
      reconnects: 0,
      pendingRestart: false,
    };
    runtimes.upsert({ ...runtime, state: "error", lastError: "timeout" });
    await flushPromises();
    expect(wrapper.get(".editor-actions").text()).toContain("停止");
    expect(wrapper.get(".editor-actions").text()).not.toContain("启动");
    runtimes.upsert({ ...runtime, state: "stopping" });
    await flushPromises();
    expect(wrapper.find(".list-item .dot-info").exists()).toBe(true);
    expect(wrapper.findAll(".editor-actions button:disabled")).toHaveLength(2);
    runtimes.upsert({ ...runtime, pid: 0, state: "error" });
    await flushPromises();
    expect(wrapper.get(".editor-actions").text()).toContain("启动");
  });
});

describe("first profile", () => {
  it.each(["empty state", "header", "dashboard link"])(
    "creates and selects the first manual profile via %s",
    async (entry) => {
      const { wrapper, profiles, router } = await renderProfiles(
        [],
        entry === "dashboard link" ? "/profiles?new=1" : "/profiles",
      );
      if (entry !== "dashboard link") {
        expect(
          wrapper.get(".first-profile #command-import-input").isVisible(),
        ).toBe(true);
        await wrapper
          .get(
            entry === "header"
              ? ".page-actions .btn-primary"
              : ".first-profile-heading button",
          )
          .trigger("click");
      }
      const save = vi
        .spyOn(backend, "saveProfile")
        .mockImplementation(async (draft) => ({
          profile: { ...draft, id: "manual" },
          pendingRestart: false,
          result: { ok: true },
        }));
      await wrapper.get("#pf-name").setValue("Manual");
      await wrapper.get("#pf-server").setValue("manual.example.test:8024");
      await wrapper.get("#pf-vkey").setValue("fixture");
      await wrapper.get(".editor-foot .btn-primary").trigger("click");
      await flushPromises();
      expect(save).toHaveBeenCalledOnce();
      expect(profiles.selected?.name).toBe("Manual");
      expect(router.currentRoute.value.query).toEqual({ id: "manual" });
    },
  );

  it("selects the first returned ID after the empty state disappears", async () => {
    const { wrapper, profiles, router } = await renderProfiles();
    const items = [profile("first"), profile("second")];
    mockPreview(...items);
    vi.spyOn(backend, "commitImport").mockResolvedValue({
      profiles: items,
      result: { ok: true },
    });
    await wrapper.get("#command-import-input").setValue("fixture commands");
    await wrapper.get(".parse-row button").trigger("click");
    await flushPromises();
    await wrapper.get(".commit-row button").trigger("click");
    await flushPromises();
    expect(profiles.selectedId).toBe("first");
    expect(router.currentRoute.value.query.id).toBe("first");
    expect(wrapper.get<HTMLInputElement>("#pf-name").element.value).toBe(
      "first",
    );
    expect(wrapper.find(".commit-row").exists()).toBe(false);
  });
});

describe("configuration preview", () => {
  it("ignores a late unmasked response after hiding credentials", async () => {
    const { wrapper } = await renderProfiles([profile("current")]);
    const masked = {
      path: "npc.conf",
      command: "npc -config=npc.conf",
      content: "vkey=********",
    };
    let finish!: (result: ConfigPreview) => void;
    const pending = new Promise<ConfigPreview>((resolve) => {
      finish = resolve;
    });
    const preview = vi
      .spyOn(backend, "previewConfig")
      .mockImplementation(async (_, reveal) => (reveal ? pending : masked));
    await wrapper.get("#profile-tab-preview").trigger("click");
    await flushPromises();
    const toggle = wrapper.get(".preview-toolbar .btn-ghost");
    await toggle.trigger("click");
    expect(preview).toHaveBeenLastCalledWith("current", true);
    await toggle.trigger("click");
    await flushPromises();
    expect(preview).toHaveBeenLastCalledWith("current", false);
    finish({ ...masked, content: "vkey=must-not-appear" });
    await flushPromises();
    expect(wrapper.get(".code-body").text()).toBe(masked.content);
    expect(wrapper.text()).not.toContain("must-not-appear");
  });
});

describe("command import dialog", () => {
  it("returns focus after closing the backup menu and clears search locally on Escape", async () => {
    const { wrapper } = await renderProfiles([
      profile("office"),
      profile("home"),
    ]);
    const menu = wrapper.get<HTMLDetailsElement>("details.backup-menu");
    await menu.get("summary").trigger("click");
    expect(menu.element.open).toBe(true);
    const escape = new KeyboardEvent("keydown", {
      key: "Escape",
      bubbles: true,
      cancelable: true,
    });
    menu.element.dispatchEvent(escape);
    await flushPromises();
    expect(menu.element.open).toBe(false);
    expect(document.activeElement?.textContent).toContain("备份");
    const search = wrapper.get<HTMLInputElement>(
      ".list-head input[type='search']",
    );
    await search.setValue("OFFICE");
    search.element.focus();
    await search.trigger("keydown", { key: "Escape" });
    expect(search.element.value).toBe("");
    expect(document.activeElement).toBe(search.element);
  });

  it.each(["keep", "discard"])(
    "asks before replacing edits made during import: %s",
    async (choice) => {
      const { wrapper, profiles, router } = await renderProfiles([
        profile("current"),
      ]);
      const items = [profile("first"), profile("second")];
      mockPreview(...items);
      let resolve!: (value: ProfilesSaveResult) => void;
      const commit = vi.spyOn(backend, "commitImport").mockReturnValue(
        new Promise((done) => {
          resolve = done;
        }),
      );
      const toggle = wrapper.get(".backup-popover .backup-item");
      await toggle.trigger("click");
      await wrapper.get("#import-command").setValue("fixture commands");
      await wrapper.get(".import-actions button").trigger("click");
      await flushPromises();
      expect(wrapper.find("#import-command").exists()).toBe(false);
      const save = wrapper.get(".modal-foot .btn-primary");
      await save.trigger("click");
      expect(toggle.attributes("disabled")).toBeDefined();
      expect(
        wrapper.get(".review-profile").attributes("disabled"),
      ).toBeDefined();
      expect(
        wrapper.get(".candidate-selection input").attributes("disabled"),
      ).toBeDefined();
      await save.trigger("click");
      await wrapper.get("#pf-name").setValue("Unsaved draft");
      resolve({ profiles: items, result: { ok: true } });
      await flushPromises();
      expect(commit).toHaveBeenCalledOnce();
      expect(profiles.selectedId).toBe("current");
      expect(wrapper.get(".modal-head").text()).toContain("放弃未保存");
      await wrapper
        .get(
          choice === "keep"
            ? ".modal-foot .btn-ghost"
            : ".modal-foot .btn-danger",
        )
        .trigger("click");
      await flushPromises();
      expect(wrapper.get<HTMLInputElement>("#pf-name").element.value).toBe(
        choice === "keep" ? "Unsaved draft" : "first",
      );
      expect(profiles.selectedId).toBe(choice === "keep" ? "current" : "first");
      if (choice === "discard")
        expect(router.currentRoute.value.query.id).toBe("first");
      await toggle.trigger("click");
      expect(
        wrapper.get<HTMLTextAreaElement>("#import-command").element.value,
      ).toBe("");
      expect(wrapper.find(".review-profile").exists()).toBe(false);
      expect(profiles.items).toHaveLength(3);
    },
  );

  it("retains the edited review on failure and consumes it on retry", async () => {
    const { wrapper, profiles } = await renderProfiles([profile("current")]);
    mockPreview(profile("next"));
    const commit = vi
      .spyOn(backend, "commitImport")
      .mockRejectedValueOnce(new Error("temporary failure"))
      .mockResolvedValueOnce({
        profiles: [profile("next")],
        result: { ok: true },
      });
    await wrapper.get(".backup-popover .backup-item").trigger("click");
    await wrapper.get("#import-command").setValue("fixture command");
    await wrapper.get(".import-actions button").trigger("click");
    await flushPromises();
    const key = wrapper.get<HTMLInputElement>('input[id$="-admit"]');
    expect(key.attributes("type")).toBe("password");
    await key.setValue("first");
    await key.setValue("");
    await wrapper.get('input[id$="-admit"]').setValue("corrected");
    await wrapper.get(".modal-foot .btn-primary").trigger("click");
    await flushPromises();
    expect(profiles.importCommitInFlight).toBe(false);
    expect(key.element.value).toBe("corrected");
    await wrapper.get(".modal-foot .btn-primary").trigger("click");
    await flushPromises();
    expect(commit.mock.calls[1][0][0].admitKey).toBe("corrected");
    expect(profiles.items).toHaveLength(2);
    expect(wrapper.find(".review-profile").exists()).toBe(false);
  });
});
