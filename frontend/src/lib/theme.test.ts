import { nextTick, ref } from "vue";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  normalizeTheme,
  readThemePreference,
  rememberThemePreference,
  watchTheme,
} from "./theme";

afterEach(() => {
  vi.unstubAllGlobals();
  localStorage.clear();
});

describe("theme preference", () => {
  it("uses the system for missing or unrecognized preferences", () => {
    expect(normalizeTheme(null)).toBe("system");
    expect(normalizeTheme("unknown")).toBe("system");
    expect(readThemePreference()).toBe("system");
  });

  it("follows live system changes only in system mode and cleans up", async () => {
    const media = new EventTarget() as EventTarget & { matches: boolean };
    media.matches = true;
    vi.stubGlobal("matchMedia", () => media);
    const mode = ref("system");
    const stop = watchTheme(() => mode.value);
    expect(document.documentElement.dataset.theme).toBe("dark");
    expect(document.documentElement.dataset.themeMode).toBe("system");
    media.matches = false;
    media.dispatchEvent(new Event("change"));
    expect(document.documentElement.dataset.theme).toBe("light");
    mode.value = "dark";
    await nextTick();
    expect(document.documentElement.dataset.theme).toBe("dark");
    rememberThemePreference(mode.value);
    expect(readThemePreference()).toBe("dark");
    media.dispatchEvent(new Event("change"));
    expect(document.documentElement.dataset.theme).toBe("dark");
    stop();
    mode.value = "light";
    await nextTick();
    expect(document.documentElement.dataset.theme).toBe("dark");
  });

  it("works when media queries are unavailable", () => {
    vi.stubGlobal("matchMedia", undefined);
    const stop = watchTheme(() => "system");
    expect(document.documentElement.dataset.theme).toBe("light");
    stop();
  });

  it("applies the initial theme even when the WebView exposes no listeners", () => {
    vi.stubGlobal("matchMedia", () => ({ matches: true }));
    const stop = watchTheme(() => "system");
    expect(document.documentElement.dataset.theme).toBe("dark");
    stop();
  });

  it("falls back to legacy MediaQueryList listeners", async () => {
    const listeners = new Set<() => void>();
    const mediaState = {
      matches: false,
      addListener(listener: () => void) {
        listeners.add(listener);
      },
      removeListener(listener: () => void) {
        listeners.delete(listener);
      },
    };
    const media = mediaState as unknown as MediaQueryList;
    vi.stubGlobal("matchMedia", () => media);
    const mode = ref("system");
    const stop = watchTheme(() => mode.value);

    expect(document.documentElement.dataset.theme).toBe("light");
    mediaState.matches = true;
    listeners.forEach((listener) => listener());
    expect(document.documentElement.dataset.theme).toBe("dark");

    mode.value = "light";
    await nextTick();
    listeners.forEach((listener) => listener());
    expect(document.documentElement.dataset.theme).toBe("light");

    stop();
    expect(listeners.size).toBe(0);
  });
});
