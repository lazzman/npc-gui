import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { afterEach, describe, expect, it, vi } from "vitest";
import { mockEmit } from "@/lib/mockBus";
import TrayPanelView from "./TrayPanelView.vue";

enableAutoUnmount(afterEach);
afterEach(() => {
  delete window.go;
});

const profiles = [
  {
    ID: "one",
    Name: "公司跳板",
    Host: "office.example.test",
    State: "online",
    Protocol: "tls",
    Active: true,
  },
  {
    ID: "two",
    Name: "家庭 NAS",
    Host: "home.example.test",
    State: "stopped",
    Protocol: "ws",
    Active: false,
  },
  {
    ID: "three",
    Name: "测试环境",
    Host: "lab.example.test",
    State: "error",
    Protocol: "kcp",
    Active: false,
  },
];

function sendSnapshot(
  reply = true,
  message = "",
  items: typeof profiles | null = profiles,
) {
  mockEmit("tray:state", {
    Reply: reply,
    Message: message,
    Snapshot: { Profiles: items, Theme: "dark", LaunchAtLogin: false },
  });
}

async function mountPanel() {
  const bridge = {
    Connect: vi.fn(),
    Show: vi.fn(),
    Send: vi.fn(),
    Close: vi.fn(),
  };
  window.go = { main: { TrayPanel: bridge } };
  const wrapper = mount(TrayPanelView, { attachTo: document.body });
  sendSnapshot();
  await flushPromises();
  return { wrapper, bridge };
}

describe("tray panel", () => {
  it("renders once, filters profiles and waits for an acknowledgement before enabling controls", async () => {
    const { wrapper, bridge } = await mountPanel();
    expect(bridge.Connect).toHaveBeenCalledOnce();
    expect(bridge.Show).toHaveBeenCalledOnce();
    await wrapper.findAll(".tray-tabs button")[2].trigger("click");
    expect(wrapper.findAll(".tray-row")).toHaveLength(1);
    await wrapper.get(".tray-row .switch").trigger("click");
    expect(bridge.Send).toHaveBeenCalledWith("start", "three");
    expect(wrapper.get(".tray-list").attributes("aria-busy")).toBe("true");
    expect(wrapper.find(".tray-name .spinner").exists()).toBe(true);
    sendSnapshot(false);
    await flushPromises();
    expect(
      wrapper.get(".tray-row .switch").attributes("disabled"),
    ).toBeDefined();
    sendSnapshot(true, "尚未配置 npc");
    await flushPromises();
    expect(wrapper.get('[role="alert"]').text()).toContain("尚未配置 npc");
    expect(wrapper.find(".tray-name .spinner").exists()).toBe(false);
    expect(
      wrapper.get(".tray-row .switch").attributes("disabled"),
    ).toBeUndefined();
    expect(bridge.Show).toHaveBeenCalledOnce();
  });

  it("requires confirmation for a bulk stop and closes only the panel on Escape", async () => {
    const { wrapper, bridge } = await mountPanel();
    await wrapper.findAll(".tray-bulk button")[1].trigger("click");
    await flushPromises();
    expect(document.activeElement?.textContent?.trim()).toBe("取消");
    expect(wrapper.findAll(".tray-bulk button")[1].text()).toBe("取消");
    expect(bridge.Send).not.toHaveBeenCalled();
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));
    await flushPromises();
    expect(bridge.Close).not.toHaveBeenCalled();
    expect(wrapper.text()).not.toContain("确认停止");
    expect(document.activeElement?.textContent?.trim()).toBe("全部停止");
    await wrapper.findAll(".tray-bulk button")[1].trigger("click");
    await wrapper.get(".confirm-stop").trigger("click");
    expect(bridge.Send).toHaveBeenCalledWith("stopAll", "");
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));
    expect(bridge.Close).toHaveBeenCalledOnce();
  });

  it("sends quit rather than toggling launch at login and closes once", async () => {
    const { wrapper, bridge } = await mountPanel();
    await wrapper.get(".tray-footer > button").trigger("click");
    await flushPromises();
    window.dispatchEvent(new Event("blur"));
    expect(bridge.Send).toHaveBeenCalledWith("quit", "");
    expect(bridge.Close).toHaveBeenCalledOnce();
  });

  it("drops a pending confirmation when switching filters", async () => {
    const { wrapper, bridge } = await mountPanel();
    await wrapper.findAll(".tray-bulk button")[1].trigger("click");
    await wrapper.findAll(".tray-tabs button")[1].trigger("click");
    expect(wrapper.find(".confirm-stop").exists()).toBe(false);
    expect(bridge.Send).not.toHaveBeenCalled();
  });

  it("keeps the last row available on failure and restores batch actions on dismissal", async () => {
    const { wrapper, bridge } = await mountPanel();
    sendSnapshot(true, "未能启动连接。".repeat(50), [profiles[1]]);
    await flushPromises();
    expect(wrapper.find('.tray-bulk[role="alert"]').exists()).toBe(true);
    expect(
      wrapper.get(".tray-row .switch").attributes("disabled"),
    ).toBeUndefined();
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));
    await flushPromises();
    expect(bridge.Close).not.toHaveBeenCalled();
    expect(wrapper.find('[role="alert"]').exists()).toBe(false);
    expect(wrapper.get(".tray-bulk").text()).toContain("全部启动");
  });

  it("handles an empty snapshot, duplicate names and navigation to the selected connection", async () => {
    const { wrapper, bridge } = await mountPanel();
    sendSnapshot(true, "", null);
    await flushPromises();
    expect(wrapper.text()).toContain("打开主窗口添加连接");
    sendSnapshot(
      true,
      "",
      profiles.map((profile) => ({ ...profile, Name: "同名" })),
    );
    await flushPromises();
    expect(wrapper.text()).toContain("home.example.test");
    expect(
      wrapper.findAll(".tray-row .switch")[1].attributes("aria-label"),
    ).toContain("home.example.test");
    await wrapper.findAll(".tray-name")[1].trigger("click");
    await flushPromises();
    expect(bridge.Send).toHaveBeenCalledWith("inspect", "two");
    expect(bridge.Close).toHaveBeenCalledOnce();
  });
});
