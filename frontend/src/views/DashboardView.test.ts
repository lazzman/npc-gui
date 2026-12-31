import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { createPinia } from "pinia";
import { createMemoryHistory, createRouter } from "vue-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { backend } from "@/lib/backend";
import { emptyProfile } from "@/lib/types";
import { useLogsStore } from "@/stores/logs";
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
  const logs = useLogsStore(pinia);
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
  return { wrapper, router, runtimes, profiles, logs };
}

describe("dashboard list and inline details", () => {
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

  it("opens one row's details at a time and allows it to collapse", async () => {
    const { wrapper } = await mountDashboard();
    const rows = wrapper.findAll(".connection-trigger");
    expect(rows).toHaveLength(2);
    expect(wrapper.find(".connection-details").exists()).toBe(false);
    expect(rows[0].attributes("aria-expanded")).toBe("false");
    expect(rows[1].attributes("aria-expanded")).toBe("false");
    const slots = wrapper.findAll(".connection-detail-slot");
    expect(rows[0].attributes("aria-controls")).toBe(slots[0].attributes("id"));
    expect(rows[1].attributes("aria-controls")).toBe(slots[1].attributes("id"));
    expect(slots[0].attributes("id")).not.toBe(slots[1].attributes("id"));
    await rows[0].trigger("click");
    expect(rows[0].attributes("aria-expanded")).toBe("true");
    expect(slots[0].get(".detail-metrics").text()).toContain("321");
    await rows[1].trigger("click");
    expect(rows[0].attributes("aria-expanded")).toBe("false");
    expect(rows[1].attributes("aria-expanded")).toBe("true");
    expect(slots[0].attributes("hidden")).toBeDefined();
    expect(slots[1].get(".detail-metrics").text()).toContain("未运行");
    expect(wrapper.findAll(".connection-details")).toHaveLength(1);
    await rows[1].trigger("click");
    expect(rows[1].attributes("aria-expanded")).toBe("false");
    expect(wrapper.find(".connection-details").exists()).toBe(false);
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

  it("keeps expansion separate from process switches and follows updates", async () => {
    const { wrapper, runtimes } = await mountDashboard();
    const stop = vi
      .spyOn(backend, "stopProfile")
      .mockResolvedValue({ ok: true });
    const start = vi
      .spyOn(backend, "startProfile")
      .mockResolvedValue({ ok: true });
    const home = wrapper.findAll(".connection-trigger")[1];
    await home.trigger("click");
    expect(start).not.toHaveBeenCalled();
    await wrapper.get('[aria-label="公司跳板运行开关"]').trigger("click");
    expect(stop).toHaveBeenCalledWith("one");
    expect(home.attributes("aria-expanded")).toBe("true");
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
    expect(wrapper.get(".detail-error").text()).toContain("timeout");
    expect(wrapper.get(".detail-metrics").text()).toContain("456");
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
    await router.push("/?status=online");
    expect(wrapper.findAll(".connection-row")).toHaveLength(0);
    await router.push("/?id=two");
    await flushPromises();
    expect(wrapper.findAll(".connection-row")).toHaveLength(2);
    const home = wrapper.findAll(".connection-trigger")[1];
    expect(home.attributes("aria-expanded")).toBe("true");
    expect(document.activeElement).toBe(home.element);
    expect(router.currentRoute.value.query).toEqual({});
    await wrapper.get(".detail-heading .btn-secondary").trigger("click");
    await flushPromises();
    expect(router.currentRoute.value.query.id).toBe("two");
    expect(router.currentRoute.value.name).toBe("profiles");
  });

  it("keeps the same details open across a trip to the related logs", async () => {
    const { wrapper, router } = await mountDashboard();
    await wrapper.findAll(".connection-trigger")[1].trigger("click");
    await wrapper.get(".detail-logs button").trigger("click");
    await flushPromises();
    expect(router.currentRoute.value.name).toBe("logs");
    expect(router.currentRoute.value.query.profile).toBe("two");
    await router.push("/");
    expect(
      wrapper.get('.connection-trigger[aria-expanded="true"]').text(),
    ).toContain("家庭 NAS");
  });

  it("only shows the five most recent logs for the open connection", async () => {
    const { wrapper, logs } = await mountDashboard();
    await wrapper.findAll(".connection-trigger")[1].trigger("click");
    expect(wrapper.find(".detail-empty").exists()).toBe(true);
    logs.hydrate(
      Array.from({ length: 6 }, (_, index) => ({
        seq: index + 1,
        profileId: "two",
        time: Date.now(),
        level: "info",
        text: "entry " + (index + 1),
      })),
    );
    logs.hydrate([
      {
        seq: 1,
        profileId: "one",
        time: Date.now(),
        level: "info",
        text: "unrelated",
      },
    ]);
    await flushPromises();
    expect(wrapper.findAll(".mini-log-line")).toHaveLength(5);
    const tail = wrapper.get(".mini-logs").text();
    expect(tail).not.toContain("entry 1");
    expect(tail).not.toContain("unrelated");
    expect(tail).toContain("entry 6");
  });

  it("hides filtered details without selecting another row and forgets deleted IDs", async () => {
    const { wrapper, profiles } = await mountDashboard();
    const search = wrapper.get('[aria-label="搜索连接"]');
    await wrapper.findAll(".connection-trigger")[1].trigger("click");
    await search.setValue("office");
    expect(wrapper.find(".connection-details").exists()).toBe(false);
    await search.setValue("");
    expect(
      wrapper.get('.connection-trigger[aria-expanded="true"]').text(),
    ).toContain("家庭 NAS");
    profiles.remove("two");
    await flushPromises();
    expect(profiles.dashboardDetailId).toBe("");
    expect(wrapper.find(".connection-details").exists()).toBe(false);
  });

  it("displays structured timestamps and levels once without changing the original logs", async () => {
    const { wrapper, logs } = await mountDashboard();
    const text =
      'time=2026-01-01T12:34:56.120Z level=WARN module=client msg="retry"';
    logs.hydrate([
      { seq: 1, profileId: "one", time: Date.now(), level: "info", text },
      {
        seq: 2,
        profileId: "one",
        time: Date.now(),
        level: "info",
        text: "time=unknown level=WARN keep me",
      },
    ]);
    await wrapper.get(".connection-trigger").trigger("click");
    const [structured, plain] = wrapper.findAll(".mini-log-line");
    expect(structured.get(".mini-log-level").text()).toBe("WRN");
    expect(structured.get(".mini-log-message").text()).toBe(
      'module=client msg="retry"',
    );
    expect(plain.get(".mini-log-message").text()).toBe(
      "time=unknown level=WARN keep me",
    );
    expect(logs.get("one")[0]).toMatchObject({ level: "info", text });
  });

  it("keeps error recovery scoped to the expanded connection", async () => {
    const { wrapper, router, runtimes } = await mountDashboard();
    runtimes.upsert({
      profileId: "one",
      state: "error",
      lastError: "timeout",
      reconnects: 1,
      pendingRestart: false,
    });
    await wrapper.get(".connection-trigger").trigger("click");
    await wrapper.get(".detail-error button").trigger("click");
    await flushPromises();
    expect(router.currentRoute.value.query).toEqual({
      profile: "one",
      level: "error",
    });
  });
});
