import { hasActiveProcess } from "./connection-filter";
import { mockBackend } from "./mock";

export async function previewTray(action: string, id = "") {
  switch (action) {
    case "start":
      await mockBackend.startProfile(id);
      break;
    case "stop":
      await mockBackend.stopProfile(id);
      break;
    case "startAll":
      await mockBackend.startAll();
      break;
    case "stopAll":
      await mockBackend.stopAll();
      break;
    case "enableLogin":
    case "disableLogin":
      await mockBackend.saveSettings({
        ...(await mockBackend.getSettings()),
        launchAtLogin: action === "enableLogin",
      });
      break;
    case "open":
      location.assign("/");
      break;
    case "settings":
      location.assign("/#/settings");
      break;
    case "inspect":
      location.assign("/#/?id=" + encodeURIComponent(id));
      break;
    case "quit":
      window.close();
      break;
  }
  const { settings, profiles, runtimes } = await mockBackend.getBootstrap();
  return {
    Theme: settings.theme,
    LaunchAtLogin: settings.launchAtLogin,
    Profiles: profiles.map((profile) => {
      const runtime = runtimes.find((item) => item.profileId === profile.id);
      return {
        ID: profile.id,
        Name: profile.name,
        Host: profile.server,
        Protocol: profile.connType,
        State: runtime?.state ?? "stopped",
        Active: runtime ? hasActiveProcess(runtime) : false,
      };
    }),
  };
}
