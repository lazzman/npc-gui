import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { createPinia } from "pinia";
import { createMemoryHistory, createRouter } from "vue-router";
import { afterEach, describe, expect, it } from "vitest";
import AppShell from "./AppShell.vue";

enableAutoUnmount(afterEach);

async function mountShell() {
  const pinia = createPinia();
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      {
        path: "/",
        name: "dashboard",
        component: { template: '<input id="probe-input" />' },
      },
      {
        path: "/profiles",
        name: "profiles",
        component: { template: "<div>profiles</div>" },
      },
      {
        path: "/logs",
        name: "logs",
        component: { template: "<div>logs</div>" },
      },
      {
        path: "/settings",
        name: "settings",
        component: { template: "<div>settings</div>" },
      },
    ],
  });
  await router.push("/");
  await router.isReady();
  const wrapper = mount(AppShell, {
    attachTo: document.body,
    global: {
      plugins: [pinia, router],
      stubs: {
        ImportCommandDialog: true,
        ModalDialog: true,
      },
    },
  });
  await flushPromises();
  return { wrapper, router };
}

describe("AppShell keyboard shortcuts", () => {
  it("ignores Ctrl/Cmd+1-4 while typing inside an input and navigates outside inputs", async () => {
    const { wrapper, router } = await mountShell();
    const input = wrapper.get<HTMLInputElement>("#probe-input").element;
    input.focus();

    const typingEvent = new KeyboardEvent("keydown", {
      key: "2",
      ctrlKey: true,
      bubbles: true,
      cancelable: true,
    });
    input.dispatchEvent(typingEvent);
    await flushPromises();

    expect(typingEvent.defaultPrevented).toBe(false);
    expect(router.currentRoute.value.name).toBe("dashboard");

    const globalEvent = new KeyboardEvent("keydown", {
      key: "2",
      ctrlKey: true,
      bubbles: true,
      cancelable: true,
    });
    document.body.dispatchEvent(globalEvent);
    await flushPromises();

    expect(globalEvent.defaultPrevented).toBe(true);
    expect(router.currentRoute.value.name).toBe("profiles");
  });
});
