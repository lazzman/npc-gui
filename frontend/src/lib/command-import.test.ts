import { describe, expect, it } from "vitest";
import { applyCommandProfile } from "./command-import";
import { emptyProfile } from "./types";

describe("applyCommandProfile", () => {
  it("clears connection-specific options absent from the new command", () => {
    const target = emptyProfile();
    target.name = "Keep this label";
    target.admitKey = "old-admit-key";
    target.subprotocol = "old-protocol";
    target.proxyUrl = "socks5://old-proxy.example.test:1080";
    target.localIp = "192.0.2.10";
    target.ntpServer = "old-ntp.example.test";

    const source = emptyProfile();
    source.name = "New server";
    source.server = "new.example.test:8024/ws";
    source.vkey = "new-client-key";
    source.connType = "auto";

    applyCommandProfile(target, source);

    expect(target).toMatchObject({
      name: "Keep this label",
      server: "new.example.test:8024/ws",
      vkey: "new-client-key",
      connType: "auto",
      admitKey: "",
      subprotocol: "",
      proxyUrl: "",
      localIp: "",
      ntpServer: "",
    });
  });
});
