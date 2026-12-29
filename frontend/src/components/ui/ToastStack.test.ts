import { enableAutoUnmount, mount } from "@vue/test-utils";
import { createPinia } from "pinia";
import { afterEach, describe, expect, it } from "vitest";
import { useAppStore } from "@/stores/app";
import ToastStack from "./ToastStack.vue";

enableAutoUnmount(afterEach);

describe("ToastStack accessibility", () => {
  it("avoids nested aria-live regions and sets per-toast live roles", () => {
    const pinia = createPinia();
    const app = useAppStore(pinia);
    app.toast("info", "普通提示");
    app.toast("error", "严重错误", "请检查配置");

    const wrapper = mount(ToastStack, {
      global: { plugins: [pinia] },
    });

    const stack = wrapper.get(".toast-stack");
    expect(stack.attributes("aria-live")).toBeUndefined();

    const toasts = wrapper.findAll(".toast");
    expect(toasts).toHaveLength(2);
    expect(toasts[0].attributes("role")).toBe("status");
    expect(toasts[0].attributes("aria-live")).toBe("polite");
    expect(toasts[0].attributes("aria-atomic")).toBe("true");

    expect(toasts[1].attributes("role")).toBe("alert");
    expect(toasts[1].attributes("aria-live")).toBe("assertive");
    expect(toasts[1].attributes("aria-atomic")).toBe("true");
  });
});
