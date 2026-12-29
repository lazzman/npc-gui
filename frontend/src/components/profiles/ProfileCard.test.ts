import { enableAutoUnmount, mount } from "@vue/test-utils";
import { afterEach, describe, expect, it } from "vitest";
import { emptyProfile, type RuntimeInfo } from "@/lib/types";
import ProfileCard from "./ProfileCard.vue";

enableAutoUnmount(afterEach);

function makeRuntime(overrides: Partial<RuntimeInfo> = {}): RuntimeInfo {
  return {
    profileId: "p1",
    state: "online",
    reconnects: 0,
    pendingRestart: false,
    ...overrides,
  };
}

describe("ProfileCard restart action", () => {
  it("shows and emits restart only when active and pendingRestart", async () => {
    const profile = {
      ...emptyProfile(),
      id: "p1",
      name: "生产通道",
      server: "nps.example.test:8024",
      vkey: "fixture",
    };

    const steady = mount(ProfileCard, {
      props: {
        profile,
        runtime: makeRuntime({ state: "online", pendingRestart: false }),
        now: Date.now(),
      },
    });
    expect(steady.find(".mini-btn.is-restart").exists()).toBe(false);

    const pending = mount(ProfileCard, {
      props: {
        profile,
        runtime: makeRuntime({ state: "online", pendingRestart: true }),
        now: Date.now(),
      },
    });
    const restartBtn = pending.get(".mini-btn.is-restart");
    await restartBtn.trigger("click");
    expect(pending.emitted("restart")).toHaveLength(1);

    await pending.setProps({ busy: true });
    expect(restartBtn.attributes("disabled")).toBeDefined();
  });
});
