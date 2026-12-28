import type { Profile } from "@/lib/types";

export function showAdmitKey(profile: Profile): boolean {
  return (
    !!profile.admitKey || ["auto", "http", "https"].includes(profile.connType)
  );
}

export function showSubprotocol(profile: Profile): boolean {
  return (
    !!profile.subprotocol ||
    ["auto", "http", "https", "ws", "wss"].includes(profile.connType)
  );
}

export function applyCommandProfile(target: Profile, source: Profile): void {
  if (!target.name.trim()) target.name = source.name;
  target.server = source.server;
  target.vkey = source.vkey;
  target.connType = source.connType;
  target.autoReconnection = source.autoReconnection;
  target.proxyUrl = source.proxyUrl || "";
  target.admitKey = source.admitKey || "";
  target.subprotocol = source.subprotocol || "";
  target.localIp = source.localIp || "";
  target.dnsServer = source.dnsServer || "";
  target.ntpServer = source.ntpServer || "";
  target.ntpInterval = source.ntpInterval ?? 0;
  target.disconnectTimeout = source.disconnectTimeout ?? 0;
  target.keepalive = source.keepalive ?? 0;
  target.protoVersion = source.protoVersion ?? null;
  target.skipTlsVerify = source.skipTlsVerify ?? false;
  target.disableP2p = source.disableP2p ?? false;
  target.logLevel = source.logLevel || "";
}
