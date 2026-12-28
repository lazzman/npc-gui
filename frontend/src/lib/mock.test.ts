import { describe, expect, it, vi } from "vitest";
import { mockBackend } from "./mock";

describe("mock launch command import", () => {
  it("imports from an empty list without reading a profile template", async () => {
    vi.resetModules();
    const { mockBackend: isolated } = await import("./mock");
    const initial = await isolated.getBootstrap();
    for (const profile of initial.profiles)
      await isolated.deleteProfile(profile.id);
    const parsed = await isolated.importCommand(
      'docker run -t duan2001/npc -launch "npc://one@edge.example.test:8024/" --launch=npc://two@next.example.test:8024/ws -proxy=socks5://proxy.example.test:1080 -proto_version=0',
    );
    expect(parsed.errors).toEqual([]);
    expect(parsed.candidates.map((item) => item.profile.server)).toEqual([
      "edge.example.test:8024/",
      "next.example.test:8024/ws",
    ]);
    for (const { profile } of parsed.candidates) {
      expect(profile.protoVersion).toBe(0);
      expect(profile.proxyUrl).toBe("socks5://proxy.example.test:1080");
      expect(profile.remark).toBeUndefined();
    }
    await isolated.commitImport(parsed.candidates.map((item) => item.profile));
    const next = await isolated.importCommand(
      "npc://fresh@fresh.example.test:8024/ws",
    );
    expect(next.candidates[0].profile.proxyUrl).toBeUndefined();
  });

  it.each([
    "-launch=npc://bad@next.example.test:8024/ws?type=tcp&subprotocol=binary",
    "-launch=npc://bad@next.example.test:8024/ws?admit_key=private-value%ZZ",
    "-proto_version=private-value",
    "-server=next.example.test:8024",
  ])(
    "rejects a bad batch without exposing option values: %s",
    async (option) => {
      const result = await mockBackend.importCommand(
        "npc -launch=npc://fixture@edge.example.test:8024 " + option,
      );
      expect(result.candidates).toEqual([]);
      expect(result.errors.length).toBeGreaterThan(0);
      expect(result.errors.join(" ")).not.toContain("private-value");
    },
  );

  it("keeps Docker launch-link options available for review", async () => {
    const result = await mockBackend.importCommand(
      'docker run -d --restart=always --name npc --net=host duan2001/npc -launch="npc://demo-vkey@edge.example.test:8024/ws?type=auto&subprotocol=binary&admit_key=demo-admit-key"',
    );
    expect(result.errors).toEqual([]);
    expect(result.candidates).toHaveLength(1);
    expect(result.candidates[0].profile).toMatchObject({
      server: "edge.example.test:8024/ws",
      vkey: "demo-vkey",
      connType: "auto",
      subprotocol: "binary",
      admitKey: "demo-admit-key",
    });
  });

  it("continues to parse older server and vkey command flags", async () => {
    const result = await mockBackend.importCommand(
      "npc -server=edge.example.test:8024 -vkey=demo-vkey -type=tls",
    );
    expect(result.errors).toEqual([]);
    expect(result.candidates[0].profile).toMatchObject({
      server: "edge.example.test:8024",
      vkey: "demo-vkey",
      connType: "tls",
    });
  });
});
