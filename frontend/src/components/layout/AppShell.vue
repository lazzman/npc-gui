<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import {
  connectionFilter,
  connectionFilters,
  matchesConnectionFilter,
} from "@/lib/connection-filter";
import {
  LayoutDashboard,
  Cable,
  TerminalSquare,
  Settings2,
  Sun,
  Moon,
  Monitor,
  Keyboard,
  ScanLine,
  Download,
  RotateCw,
} from "lucide-vue-next";
import { useAppStore } from "@/stores/app";
import { useProfilesStore } from "@/stores/profiles";
import { useRuntimesStore } from "@/stores/runtimes";
import { useLogsStore } from "@/stores/logs";
import { formatPercent } from "@/lib/format";
import BrandMark from "./BrandMark.vue";
import ModalDialog from "@/components/ui/ModalDialog.vue";
import ImportCommandDialog from "@/components/profiles/ImportCommandDialog.vue";

const app = useAppStore();
const profiles = useProfilesStore();
const runtimes = useRuntimesStore();
const logs = useLogsStore();
const route = useRoute();
const router = useRouter();
const changingTheme = ref(false);
const shortcutsOpen = ref(false);
const quickImportOpen = ref(false);

const nav = [
  { name: "dashboard", label: "总览", icon: LayoutDashboard, to: "/" },
  { name: "profiles", label: "连接配置", icon: Cable, to: "/profiles" },
  { name: "logs", label: "运行日志", icon: TerminalSquare, to: "/logs" },
  { name: "settings", label: "设置", icon: Settings2, to: "/settings" },
];

const current = computed(() => String(route.name || "dashboard"));
const selectedFilter = computed(() => connectionFilter(route.query.status));
const filterItems = computed(() =>
  connectionFilters
    .map((filter) => ({
      ...filter,
      count: profiles.items.filter((profile) =>
        matchesConnectionFilter(runtimes.stateOf(profile.id), filter.key),
      ).length,
    }))
    .filter(
      ({ key, count }) =>
        key !== "pending" || count > 0 || selectedFilter.value === "pending",
    ),
);
const themeLabel = computed(() =>
  app.theme === "light" ? "明色" : app.theme === "dark" ? "暗色" : "跟随系统",
);
const themeShortLabel = computed(() =>
  app.theme === "light" ? "明色" : app.theme === "dark" ? "暗色" : "系统",
);
const settingsAlertTitle = computed(() => {
  if (!app.binary) return "尚未配置 npc 核心";
  if (app.updateDownloading) return "正在下载客户端更新";
  if (app.updateReady) return "客户端新版本已就绪，点击重启更新";
  if (app.updateAvailable) return "发现客户端新版本";
  return undefined;
});

const sidebarUpdate = computed(() => {
  if (app.updateDownloading) {
    if (app.updateCanceling) {
      return {
        kind: "downloading" as const,
        label: "取消中",
        title: "正在取消客户端更新下载，点击查看详情",
      };
    }
    const p = app.activeUpdateProgress;
    const isTransfer =
      (p?.total ?? 0) > 0 &&
      !(p?.stage || "").includes("校验") &&
      !(p?.stage || "").includes("解压");
    return {
      kind: "downloading" as const,
      label: isTransfer
        ? `更新 ${formatPercent(p?.percent)}`
        : p?.stage || "更新中",
      title: "正在下载客户端更新，点击查看进度",
    };
  }
  if (app.updateReady) {
    const v = app.update.stagedVersion || app.update.latest?.version || "";
    return {
      kind: "ready" as const,
      label: v ? `重启更新 v${v}` : "重启更新",
      title: "新版本已校验就绪，点击前往安装",
    };
  }
  if (app.updateApplying) {
    return {
      kind: "applying" as const,
      label: "正在更新",
      title: "正在替换应用文件并准备重启",
    };
  }
  return null;
});

async function openUpdateSection(): Promise<void> {
  if (route.name !== "settings") {
    await router.push("/settings");
  }
  await nextTick();
  const target = document.getElementById("settings-maintenance");
  if (target) {
    target.scrollIntoView({ behavior: "smooth", block: "start" });
  } else {
    document
      .querySelector<HTMLElement>("main.main")
      ?.scrollTo({ top: 0, behavior: "smooth" });
  }
}

async function applyTheme(next: string): Promise<boolean> {
  changingTheme.value = true;
  try {
    const result = await app.patchSettings({ theme: next });
    if (!result.ok) {
      app.toast("error", "外观保存失败", result.message);
      return false;
    }
    return true;
  } finally {
    changingTheme.value = false;
  }
}

async function cycleTheme(): Promise<void> {
  const order = ["system", "light", "dark"];
  const next = order[(order.indexOf(app.theme) + 1) % order.length];
  await applyTheme(next);
}

watch(
  () => profiles.importDialogSeq,
  () => {
    if (current.value === "dashboard") quickImportOpen.value = true;
  },
);

function triggerQuickImport(): void {
  if (current.value === "profiles" && profiles.items.length > 0) {
    profiles.requestImportDialog();
    return;
  }
  quickImportOpen.value = true;
}

async function onQuickImported(id: string): Promise<void> {
  quickImportOpen.value = false;
  if (id) {
    profiles.select(id);
    if (current.value === "profiles") {
      await router.replace({ name: "profiles", query: { id } });
    } else if (current.value === "dashboard") {
      await router.replace({ name: "dashboard", query: { id } });
    }
  }
  await app.refresh();
}

function onGlobalKeydown(event: KeyboardEvent): void {
  if (event.defaultPrevented || event.isComposing || event.keyCode === 229)
    return;
  if (document.querySelector('[role="dialog"][aria-modal="true"]')) return;
  const target = event.target as HTMLElement | null;
  const typing = Boolean(
    target &&
    (target.tagName === "INPUT" ||
      target.tagName === "TEXTAREA" ||
      target.tagName === "SELECT" ||
      target.isContentEditable),
  );
  if (
    !typing &&
    (event.metaKey || event.ctrlKey) &&
    !event.altKey &&
    !event.shiftKey
  ) {
    const idx = Number(event.key) - 1;
    if (idx >= 0 && idx < nav.length) {
      event.preventDefault();
      void router.push(nav[idx].to);
      return;
    }
  }
  if (!typing && event.key === "?" && !event.metaKey && !event.ctrlKey) {
    event.preventDefault();
    shortcutsOpen.value = !shortcutsOpen.value;
  }
}

onMounted(() => {
  window.addEventListener("keydown", onGlobalKeydown);
});

onUnmounted(() => {
  window.removeEventListener("keydown", onGlobalKeydown);
});
</script>

<template>
  <div class="shell">
    <aside class="app-sidebar" aria-label="NPC GUI 导航">
      <RouterLink class="brand" to="/" aria-label="NPC GUI 总览">
        <BrandMark :size="25" />
        <strong>NPC GUI</strong>
      </RouterLink>

      <nav class="sidebar-nav" aria-label="主导航">
        <template v-for="item in nav" :key="item.name">
          <RouterLink
            :to="item.to"
            class="nav-link"
            :class="{
              active: current === item.name,
              'nav-settings': item.name === 'settings',
            }"
            :aria-current="current === item.name ? 'page' : undefined"
            :title="item.name === 'settings' ? settingsAlertTitle : undefined"
          >
            <component
              :is="item.icon"
              :size="17"
              :stroke-width="1.7"
              aria-hidden="true"
            />
            <span>{{ item.label }}</span>
            <small
              v-if="item.name === 'dashboard' && profiles.items.length"
              class="nav-count"
              >{{ profiles.items.length }}</small
            >
            <small
              v-else-if="item.name === 'logs' && logs.all.length"
              class="nav-count"
              >{{ logs.all.length > 999 ? "999+" : logs.all.length }}</small
            >
            <span
              v-else-if="item.name === 'settings' && settingsAlertTitle"
              class="settings-indicator dot dot-warn"
            />
            <span
              v-if="item.name === 'settings' && settingsAlertTitle"
              class="sr-only"
              >{{ settingsAlertTitle }}</span
            >
          </RouterLink>
          <div
            v-if="
              item.name === 'dashboard' &&
              current === 'dashboard' &&
              profiles.items.length
            "
            class="sidebar-filters"
            role="group"
            aria-label="按状态筛选连接"
          >
            <RouterLink
              v-for="filter in filterItems"
              :key="filter.key"
              :to="{
                name: 'dashboard',
                query: filter.key === 'all' ? {} : { status: filter.key },
              }"
              class="filter-link"
              :class="{ active: selectedFilter === filter.key }"
              :aria-current="selectedFilter === filter.key ? 'true' : 'false'"
            >
              <span>{{ filter.label }}</span
              ><small class="nav-count">{{ filter.count }}</small>
            </RouterLink>
          </div>
        </template>
      </nav>

      <div class="sidebar-footer">
        <button
          v-if="sidebarUpdate"
          type="button"
          class="sidebar-update btn btn-ghost btn-sm"
          :title="sidebarUpdate.title"
          @click="openUpdateSection"
        >
          <Download
            v-if="sidebarUpdate.kind === 'downloading'"
            :size="14"
            aria-hidden="true"
          />
          <RotateCw v-else :size="14" aria-hidden="true" />
          <span class="ellipsis">{{ sidebarUpdate.label }}</span>
        </button>
        <button
          v-if="current !== 'dashboard'"
          class="sidebar-import btn btn-secondary btn-sm"
          type="button"
          :disabled="profiles.importCommitInFlight"
          @click="triggerQuickImport"
        >
          <ScanLine :size="15" aria-hidden="true" /> 导入命令
        </button>
        <div class="sidebar-tools">
          <button
            class="btn btn-ghost btn-sm"
            type="button"
            :disabled="changingTheme || app.settingsSaving"
            :aria-label="'切换外观，当前：' + themeLabel"
            :title="'外观：' + themeLabel"
            @click="cycleTheme"
          >
            <Sun v-if="app.theme === 'light'" :size="15" aria-hidden="true" />
            <Moon
              v-else-if="app.theme === 'dark'"
              :size="15"
              aria-hidden="true"
            />
            <Monitor v-else :size="15" aria-hidden="true" />
            {{ themeShortLabel }}
          </button>
          <button
            class="btn btn-ghost btn-icon btn-sm"
            type="button"
            aria-label="快捷键说明"
            title="快捷键说明 (?)"
            @click="shortcutsOpen = true"
          >
            <Keyboard :size="16" aria-hidden="true" />
          </button>
        </div>
        <RouterLink
          class="sidebar-core"
          to="/settings"
          :title="'GUI v' + app.version"
        >
          <span
            class="dot"
            :class="app.binary ? 'dot-online' : 'dot-warn'"
            aria-hidden="true"
          />
          <span>{{
            app.binary?.version ? "npc v" + app.binary.version : "npc 待配置"
          }}</span>
        </RouterLink>
      </div>
    </aside>
    <main class="main"><RouterView /></main>

    <ImportCommandDialog
      :open="quickImportOpen"
      @close="quickImportOpen = false"
      @imported="onQuickImported"
    />

    <ModalDialog
      :open="shortcutsOpen"
      title="键盘快捷键"
      subtitle="在非输入状态下可直接按键触发。"
      width="460px"
      @close="shortcutsOpen = false"
    >
      <dl class="shortcut-list">
        <div>
          <dt>切换主视图 <small>全局</small></dt>
          <dd class="mono">⌘ / Ctrl + 1–4</dd>
        </div>
        <div>
          <dt>保存连接配置 <small>连接页</small></dt>
          <dd class="mono">⌘ / Ctrl + S</dd>
        </div>
        <div>
          <dt>解析启动命令 <small>导入区</small></dt>
          <dd class="mono">⌘ / Ctrl + Enter</dd>
        </div>
        <div>
          <dt>聚焦搜索框 <small>总览 / 连接配置 / 运行日志</small></dt>
          <dd class="mono">/ 或 ⌘ / Ctrl + F</dd>
        </div>
        <div>
          <dt>跳转搜索命中 <small>日志页</small></dt>
          <dd class="mono">Enter / Shift+Enter</dd>
        </div>
        <div>
          <dt>跳至下一条错误 <small>日志页</small></dt>
          <dd class="mono">E</dd>
        </div>
        <div>
          <dt>打开快捷键说明 <small>全局</small></dt>
          <dd class="mono">?</dd>
        </div>
      </dl>
      <template #footer>
        <button
          class="btn btn-secondary"
          type="button"
          @click="shortcutsOpen = false"
        >
          关闭
        </button>
      </template>
    </ModalDialog>
  </div>
</template>

<style scoped>
.shell {
  display: grid;
  grid-template-columns: clamp(172px, 15.42vw, 222px) minmax(0, 1fr);
  height: 100vh;
  background: var(--bg);
  overflow: hidden;
}

.app-sidebar {
  min-height: 0;
  display: flex;
  flex-direction: column;
  border-right: 1px solid var(--border);
  background: var(--rail);
  padding: 0 11px;
}

.brand {
  height: 62px;
  flex: none;
  display: flex;
  align-items: center;
  gap: 9px;
  padding-inline: 10px;
  color: var(--text);
  font-size: 16px;
  text-decoration: none;
}

.brand strong {
  font-weight: 650;
}
.sidebar-nav {
  display: flex;
  min-height: 0;
  flex: 1;
  flex-direction: column;
  gap: 4px;
  overflow: auto;
}

.nav-link,
.filter-link {
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--text-2);
  padding: 0 10px;
  text-decoration: none;
  border: 1px solid transparent;
  border-radius: var(--radius-sm);
}

.nav-link {
  min-height: 37px;
  flex: none;
  font-weight: 550;
}
.filter-link {
  min-height: 30px;
  font-size: 13px;
}
.nav-link:hover,
.filter-link:hover {
  color: var(--text);
  background: var(--surface-hover);
  text-decoration: none;
}
.nav-link.active {
  color: var(--text);
  border-color: var(--border);
  background: var(--surface);
  font-weight: 650;
}
.filter-link.active {
  color: var(--text);
  background: var(--selected-bg);
  border-color: var(--border);
  font-weight: 600;
}
.nav-link:focus-visible,
.filter-link:focus-visible {
  outline-offset: -2px;
}
.sidebar-filters {
  display: grid;
  gap: 2px;
  margin: 1px 0 10px 19px;
  padding-left: 6px;
  border-left: 1px solid var(--border);
}
.nav-count {
  color: var(--text-3);
  margin-left: auto;
  font-size: 12px;
}
.nav-settings {
  margin-top: auto;
}
.settings-indicator {
  margin-left: auto;
  width: 6px;
  height: 6px;
}
.sidebar-footer {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 6px;
  padding: 10px 0 12px;
  margin-top: 8px;
  border-top: 1px solid var(--border);
}
.sidebar-import,
.sidebar-update {
  justify-content: flex-start;
}
.sidebar-tools {
  display: flex;
  justify-content: space-between;
}
.sidebar-core {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 2px 10px;
  color: var(--text-3);
  font-size: 12px;
}
.sidebar-core .dot {
  width: 6px;
  height: 6px;
}
.sidebar-core span:last-child {
  overflow-wrap: anywhere;
}
.main {
  min-width: 0;
  min-height: 0;
  overflow: auto;
}

.shortcut-list > div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 9px 0;
  border-bottom: 1px solid var(--border-soft);
}
.shortcut-list dt small {
  margin-left: 8px;
  color: var(--text-3);
}
.shortcut-list dd {
  padding: 2px 7px;
  margin: 0;
  border-radius: var(--radius-sm);
  background: var(--surface-2);
  font-size: 12px;
  white-space: nowrap;
}

@media (max-width: 660px) {
  .shell {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: minmax(0, 1fr) auto;
  }
  .app-sidebar {
    grid-row: 2;
    border-right: 0;
    border-top: 1px solid var(--border);
    padding: 4px 8px;
  }
  .brand,
  .sidebar-footer,
  .sidebar-filters,
  .nav-count {
    display: none;
  }
  .sidebar-nav {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 4px;
  }
  .nav-link {
    justify-content: center;
    gap: 5px;
    min-height: 40px;
    font-size: 12px;
    white-space: nowrap;
    padding: 2px;
  }
  .nav-settings {
    margin: 0;
  }
  .settings-indicator {
    margin-left: 0;
  }
}
@media (max-width: 360px) {
  .nav-link {
    position: relative;
    flex-direction: column;
    gap: 2px;
    min-height: 46px;
  }
  .settings-indicator {
    position: absolute;
    top: 6px;
    left: calc(50% + 12px);
  }
}
</style>
