import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { createPinia } from "pinia";
import { createMemoryHistory, createRouter } from "vue-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { backend } from "@/lib/backend";
import { emptyProfile } from "@/lib/types";
import { useProfilesStore } from "@/stores/profiles";
import { useRuntimesStore } from "@/stores/runtimes";
import AppShell from "@/components/layout/AppShell.vue";
import DashboardView from "./DashboardView.vue";

enableAutoUnmount(afterEach);
afterEach(() => vi.restoreAllMocks());

async function mountDashboard() {
  const pinia = createPinia();
  const profiles = useProfilesStore(pinia);
  const runtimes = useRuntimesStore(pinia);
  profiles.setAll([
    {
      ...emptyProfile(),
      id: "one",
      name: "公司跳板",
      server: "office.example.test:8024",
      connType: "tls",
    },
    {
      ...emptyProfile(),
      id: "two",
      name: "家庭 NAS",
      server: "home.example.test:8024",
      connType: "wss",
    },
  ]);
  runtimes.upsert({
    profileId: "one",
    state: "online",
    pid: 321,
    reconnects: 2,
    pendingRestart: false,
  });
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      {
        path: "/",
        component: AppShell,
        children: [
          { path: "", name: "dashboard", component: DashboardView },
          ...["settings", "profiles", "logs"].map((name) => ({
            name,
            path: name,
            component: { template: "<div />" },
          })),
        ],
      },
    ],
  });
  await router.push("/");
  await router.isReady();
  const wrapper = mount(AppShell, {
    attachTo: document.body,
    global: {
      plugins: [pinia, router],
      stubs: { ModalDialog: true, ImportCommandDialog: true },
    },
  });
  await flushPromises();
  return { wrapper, router, runtimes };
}

describe("dashboard list and inspector", () => {
  it("focuses, selects and clears search without trapping typing, IME or modal input", async () => {
    const { wrapper } = await mountDashboard();
    const search = wrapper.get<HTMLInputElement>('[aria-label="搜索连接"]');
    const keydown = (target: EventTarget, init: KeyboardEventInit) => {
      const event = new KeyboardEvent("keydown", {
        ...init,
        bubbles: true,
        cancelable: true,
      });
      target.dispatchEvent(event);
      return event.defaultPrevented;
    };
    expect(keydown(document.body, { key: "/" })).toBe(true);
    expect(document.activeElement).toBe(search.element);
    await search.setValue("HOME");
    expect(keydown(search.element, { key: "/" })).toBe(false);
    expect(keydown(search.element, { key: "Escape", isComposing: true })).toBe(
      false,
    );
    expect(search.element.value).toBe("HOME");
    expect(keydown(search.element, { key: "f", metaKey: true })).toBe(true);
    expect(search.element.selectionStart).toBe(0);
    expect(search.element.selectionEnd).toBe(4);
    expect(keydown(search.element, { key: "Escape" })).toBe(true);
    await flushPromises();
    expect(wrapper.findAll(".connection-row")).toHaveLength(2);
    await search.setValue("TLS");
    const clear = wrapper.get<HTMLButtonElement>('[aria-label="清空搜索"]');
    clear.element.focus();
    await clear.trigger("click");
    expect(document.activeElement).toBe(search.element);
    expect(search.element.value).toBe("");
    const modal = document.createElement("div");
    modal.setAttribute("role", "dialog");
    modal.setAttribute("aria-modal", "true");
    wrapper.element.append(modal);
    expect(keydown(modal, { key: "f", ctrlKey: true })).toBe(false);
    modal.remove();
    await wrapper.get(".nav-settings").trigger("click");
    await flushPromises();
    expect(keydown(document.body, { key: "/" })).toBe(false);
  });

  it("keeps the inspected profile across a trip to its logs", async () => {
    const { wrapper, router } = await mountDashboard();
    await wrapper.findAll(".connection-select")[1].trigger("click");
    await wrapper.get(".inspector-area .btn").trigger("click");
    await flushPromises();
    expect(router.currentRoute.value.query.profile).toBe("two");
    await router.push("/");
    expect(wrapper.get(".inspector-title").text()).toContain("家庭 NAS");
  });

  it("avoids conflicting batch actions while a row action is in flight", async () => {
    const { wrapper, runtimes } = await mountDashboard();
    runtimes.setBusy("one", true);
    await flushPromises();
    expect(wrapper.findAll(".list-footer button:disabled")).toHaveLength(2);
    runtimes.setBusy("one", false);
    await flushPromises();
    expect(wrapper.findAll(".list-footer button:disabled")).toHaveLength(0);
  });

  it("keeps selection separate from process switches and follows updates", async () => {
    const { wrapper, runtimes } = await mountDashboard();
    const stop = vi
      .spyOn(backend, "stopProfile")
      .mockResolvedValue({ ok: true });
    const start = vi
      .spyOn(backend, "startProfile")
      .mockResolvedValue({ ok: true });
    expect(wrapper.get(".inspector-kv").text()).toContain("321");
    await wrapper.findAll(".connection-select")[1].trigger("click");
    expect(wrapper.get(".inspector-title").text()).toContain("家庭 NAS");
    expect(start).not.toHaveBeenCalled();
    await wrapper.get('[aria-label="公司跳板运行开关"]').trigger("click");
    expect(stop).toHaveBeenCalledWith("one");
    expect(wrapper.get(".inspector-title").text()).toContain("家庭 NAS");
    await wrapper.get('[aria-label="家庭 NAS运行开关"]').trigger("click");
    expect(start).toHaveBeenCalledWith("two");
    runtimes.upsert({
      profileId: "two",
      state: "error",
      lastError: "timeout",
      pid: 456,
      reconnects: 0,
      pendingRestart: false,
    });
    await flushPromises();
    expect(wrapper.get(".inspector-alert").text()).toContain("timeout");
    expect(
      wrapper.get('[aria-label="家庭 NAS运行开关"]').attributes("aria-checked"),
    ).toBe("true");
    expect(runtimes.runningCount).toBe(2);
    expect(
      wrapper.findAll(".list-footer button")[0].attributes("disabled"),
    ).toBeDefined();
  });

  it("searches by endpoint, filters by state and accepts tray deep links", async () => {
    const { wrapper, router } = await mountDashboard();
    await wrapper.get('[aria-label="搜索连接"]').setValue("HOME.EXAMPLE");
    expect(wrapper.findAll(".connection-row")).toHaveLength(1);
    expect(wrapper.get(".inspector-title").text()).toContain("家庭 NAS");
    await router.push("/?status=online");
    expect(wrapper.findAll(".connection-row")).toHaveLength(0);
    expect(wrapper.find(".inspector-title").exists()).toBe(false);
    await router.push("/?id=two");
    expect(wrapper.findAll(".connection-row")).toHaveLength(2);
    expect(wrapper.get(".inspector-title").text()).toContain("家庭 NAS");
    await wrapper.get(".inspector-area .text-link").trigger("click");
    await flushPromises();
    expect(router.currentRoute.value.query.id).toBe("two");
    expect(router.currentRoute.value.name).toBe("profiles");
  });
});
