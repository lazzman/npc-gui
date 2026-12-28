<script setup lang="ts">
import { computed, ref } from "vue";
import { RouterLink, useRoute } from "vue-router";
import {
  LayoutDashboard,
  Cable,
  TerminalSquare,
  Settings2,
  ShieldCheck,
  Download,
} from "lucide-vue-next";
import { useAppStore } from "@/stores/app";
import { useRuntimesStore } from "@/stores/runtimes";
import BrandMark from "./BrandMark.vue";

const app = useAppStore();
const runtimes = useRuntimesStore();
const route = useRoute();
const changingTheme = ref(false);
const nav = [
  { name: "dashboard", label: "总览", icon: LayoutDashboard, to: "/" },
  { name: "profiles", label: "连接", icon: Cable, to: "/profiles" },
  { name: "logs", label: "日志", icon: TerminalSquare, to: "/logs" },
  { name: "settings", label: "设置", icon: Settings2, to: "/settings" },
];
const current = computed(() => String(route.name || "dashboard"));

async function changeTheme(event: Event): Promise<void> {
  const control = event.target as HTMLSelectElement;
  changingTheme.value = true;
  try {
    const result = await app.saveSettings({
      ...app.settings,
      theme: control.value,
    });
    if (!result.ok) {
      control.value = app.theme;
      app.toast("error", "外观保存失败", result.message);
    }
  } finally {
    changingTheme.value = false;
  }
}
</script>

<template>
  <div class="shell">
    <aside class="rail">
      <RouterLink class="brand" to="/" aria-label="NPC GUI 总览">
        <BrandMark :size="34" />
        <span class="brand-copy"
          ><strong>NPC GUI</strong><small>NPS 桌面客户端</small></span
        >
      </RouterLink>
      <nav class="nav" aria-label="主导航">
        <RouterLink
          v-for="item in nav"
          :key="item.name"
          :to="item.to"
          class="nav-item"
          :class="{ active: current === item.name }"
          :aria-current="current === item.name ? 'page' : undefined"
        >
          <component :is="item.icon" :size="18" :stroke-width="1.8" />
          <span>{{ item.label }}</span>
          <span
            v-if="item.name === 'dashboard' && runtimes.onlineCount"
            class="nav-count"
            >{{ runtimes.onlineCount }}</span
          >
          <span
            v-if="item.name === 'settings' && app.updateAvailable"
            class="update-dot"
            aria-label="有可用更新"
          />
        </RouterLink>
      </nav>
      <div class="rail-bottom">
        <RouterLink to="/settings" class="core-link">
          <ShieldCheck :size="17" />
          <span
            ><strong>npc 核心</strong
            ><small>{{ app.binary?.version || "尚未配置" }}</small></span
          >
          <span class="dot" :class="app.binary ? 'dot-online' : 'dot-error'" />
        </RouterLink>
        <RouterLink
          v-if="app.updateAvailable"
          to="/settings"
          class="update-link"
          ><Download :size="14" />有可用更新</RouterLink
        >
        <label class="theme-control" for="rail-theme"
          ><span>外观</span>
          <select
            id="rail-theme"
            class="select"
            :value="app.theme"
            :disabled="changingTheme || app.settingsSaving"
            @change="changeTheme"
          >
            <option value="system">跟随系统</option>
            <option value="light">明色</option>
            <option value="dark">暗色</option>
          </select>
        </label>
        <div class="rail-version">
          <span>v{{ app.version }}</span
          ><span>{{ app.appInfo?.os }}</span>
        </div>
      </div>
    </aside>
    <main class="main"><RouterView /></main>
  </div>
</template>

<style scoped>
.shell {
  display: grid;
  grid-template-columns: var(--nav-width) minmax(0, 1fr);
  height: 100vh;
  overflow: hidden;
}
.rail {
  display: flex;
  flex-direction: column;
  padding: 28px 14px 18px;
  border-right: 1px solid var(--border);
  background: var(--rail);
  min-width: 0;
}
.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--text);
  padding: 0 6px 32px;
  text-decoration: none;
}
.brand-copy {
  display: flex;
  flex-direction: column;
  gap: 3px;
  white-space: nowrap;
}
.brand-copy strong {
  font-size: 15px;
  font-weight: 680;
  letter-spacing: -0.02em;
}
.brand-copy small {
  color: var(--text-2);
  font-size: 12px;
}
.nav {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.nav-item {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 44px;
  padding: 0 13px;
  border: 1px solid transparent;
  border-radius: var(--radius-sm);
  color: var(--text-2);
  font-weight: 550;
  text-decoration: none;
}
.nav-item:hover {
  background: var(--surface-hover);
  color: var(--text);
}
.nav-item.active {
  background: var(--rail-active);
  border-color: var(--accent-border);
  color: var(--accent);
}
.nav-count {
  margin-left: auto;
  margin-right: -13px;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.update-dot {
  margin-left: auto;
  margin-right: -13px;
  width: 7px;
  height: 7px;
  background: var(--warn);
  border-radius: 50%;
}
.rail-bottom {
  margin-top: auto;
  padding-top: 24px;
}
.core-link {
  display: flex;
  align-items: center;
  gap: 9px;
  color: var(--text-2);
  padding: 16px 4px;
  border-top: 1px solid var(--border);
  text-decoration: none;
}
.core-link > span:not(.dot) {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  gap: 2px;
}
.core-link strong {
  font-size: 12px;
  font-weight: 550;
}
.core-link small {
  font-size: 12px;
}
.update-link {
  display: flex;
  gap: 7px;
  align-items: center;
  color: var(--warn);
  padding: 0 4px 14px;
  font-size: 12px;
}
.theme-control {
  display: flex;
  flex-direction: column;
  gap: 8px;
  color: var(--text-2);
  font-size: 12px;
}
.theme-control .select {
  min-height: 35px;
  font-size: 12px;
}
.rail-version {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  padding-top: 16px;
  font-size: 12px;
  color: var(--text-3);
}
.main {
  overflow: auto;
  min-width: 0;
  min-height: 0;
}
@media (max-width: 760px) {
  .shell {
    display: flex;
    flex-direction: column;
  }
  .rail {
    flex-direction: row;
    align-items: center;
    justify-content: space-between;
    padding: 9px 14px;
    gap: 12px;
    border-right: 0;
    border-bottom: 1px solid var(--border);
  }
  .brand {
    padding: 0;
  }
  .brand-copy,
  .rail-bottom {
    display: none;
  }
  .nav {
    flex-direction: row;
    gap: 3px;
  }
  .nav-item {
    padding: 0 10px;
    min-height: 42px;
    gap: 6px;
    font-size: 13px;
  }
  .nav-count,
  .update-dot {
    display: none;
  }
  .main {
    flex: 1;
  }
}
@media (max-width: 400px) {
  .rail {
    padding: 8px 10px;
    gap: 5px;
  }
  .nav-item {
    padding: 0 8px;
    gap: 5px;
    font-size: 12px;
  }
  .brand :deep(.brand-mark) {
    width: 28px !important;
    height: 28px !important;
  }
}
</style>
