<script setup lang="ts">
import { computed, nextTick, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  connectionFilter,
  connectionFilters,
  hasActiveProcess,
  matchesConnectionFilter,
} from "@/lib/connection-filter";
import {
  ArrowRight,
  Cable,
  CheckCircle2,
  Download,
  Search,
  Plus,
  ScanLine,
  RefreshCw,
  RotateCw,
  ShieldAlert,
  TriangleAlert,
  X,
} from "lucide-vue-next";
import { useAppStore } from "@/stores/app";
import { useProfilesStore } from "@/stores/profiles";
import { useRuntimesStore } from "@/stores/runtimes";
import { useLogsStore } from "@/stores/logs";
import { useNow } from "@/composables/useNow";
import { useSearchShortcut } from "@/composables/useSearchShortcut";
import {
  connTypeLabel,
  formatBytes,
  formatDateTime,
  formatEta,
  formatPercent,
  formatSpeed,
  formatTime,
  isErrorLevel,
  levelLabel,
  relativeTime,
} from "@/lib/format";
import { backend, errorMessage } from "@/lib/backend";
import type { Profile, RuntimeInfo } from "@/lib/types";
import ProfileCard from "@/components/profiles/ProfileCard.vue";
import ConnectionDetails from "@/components/profiles/ConnectionDetails.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import ProgressBar from "@/components/ui/ProgressBar.vue";
import ModalDialog from "@/components/ui/ModalDialog.vue";
import CommandImport from "@/components/profiles/CommandImport.vue";

const app = useAppStore();
const profiles = useProfilesStore();
const runtimes = useRuntimesStore();
const logs = useLogsStore();
const router = useRouter();
const now = useNow();
const stopAllOpen = ref(false);
const applyUpdateOpen = ref(false);
const applyBackendRequiresStop = ref(false);
const globalBusy = ref(false);
const route = useRoute();
const query = ref("");
const searchInput = ref<HTMLInputElement | null>(null);
const clearSearch = useSearchShortcut(searchInput, () => {
  query.value = "";
});
const statusFilter = computed(() => connectionFilter(route.query.status));
const filtered = computed(
  () => statusFilter.value !== "all" || !!query.value.trim(),
);
const statusLabel = computed(
  () => connectionFilters.find(({ key }) => key === statusFilter.value)?.label,
);
const listEl = ref<HTMLElement | null>(null);
const dismissedUpdate = ref(
  typeof window !== "undefined"
    ? window.sessionStorage.getItem("npc_dismissed_update") || ""
    : "",
);

const visibleConnections = computed<
  { profile: Profile; runtime: RuntimeInfo }[]
>(() => {
  const term = query.value.trim().toLowerCase();
  return profiles.items
    .map((profile) => ({ profile, runtime: runtimes.get(profile.id) }))
    .filter(
      ({ profile, runtime }) =>
        matchesConnectionFilter(runtime.state, statusFilter.value) &&
        (!term ||
          [
            profile.name,
            profile.server,
            profile.remark,
            connTypeLabel(profile.connType),
          ].some((field) => field?.toLowerCase().includes(term))),
    );
});

const alerts = computed(() => logs.alerts.slice(-6).reverse());
const profileName = (id?: string) =>
  profiles.items.find((profile) => profile.id === id)?.name || "未知连接";
const canStart = computed(() =>
  profiles.items.some((profile) => !hasActiveProcess(runtimes.get(profile.id))),
);
const batchLocked = computed(
  () =>
    globalBusy.value || profiles.items.some(({ id }) => runtimes.isBusy(id)),
);

watch(
  () => route.query.id,
  async (id) => {
    if (typeof id !== "string" || route.name !== "dashboard") return;
    if (!profiles.items.some((profile) => profile.id === id)) {
      await router.replace({
        name: "dashboard",
        query:
          statusFilter.value === "all" ? {} : { status: statusFilter.value },
      });
      return;
    }
    query.value = "";
    profiles.dashboardDetailId = id;
    profiles.select(id);
    await router.replace({ name: "dashboard" });
    await nextTick();
    if (profiles.dashboardDetailId !== id) return;
    const trigger = listEl.value?.querySelector<HTMLButtonElement>(
      '.connection-trigger[aria-expanded="true"]',
    );
    trigger?.focus({ preventScroll: true });
    if (trigger) revealConnection(trigger);
  },
  { immediate: true },
);

function revealConnection(trigger: HTMLButtonElement): void {
  const viewport = trigger.closest("main")?.getBoundingClientRect();
  if (!viewport) return;
  const row = trigger.getBoundingClientRect();
  if (row.top < viewport.top || row.bottom + 96 > viewport.bottom) {
    trigger.scrollIntoView?.({ block: "start", inline: "nearest" });
  }
}

async function toggleDetails(
  profileId: string,
  trigger: HTMLButtonElement,
): Promise<void> {
  if (profiles.dashboardDetailId === profileId) {
    profiles.dashboardDetailId = "";
    return;
  }
  profiles.dashboardDetailId = profileId;
  profiles.select(profileId);
  await nextTick();
  if (trigger.isConnected) revealConnection(trigger);
}

function clearFilters(): void {
  clearSearch();
  void router.replace({ name: "dashboard" });
}

async function start(profile: Profile): Promise<void> {
  if (runtimes.isBusy(profile.id)) return;
  runtimes.setBusy(profile.id, true);
  try {
    const result = await backend.startProfile(profile.id);
    if (!result.ok) app.toast("error", "启动失败", result.message);
  } catch (err) {
    app.toast("error", "启动失败", errorMessage(err));
  } finally {
    runtimes.setBusy(profile.id, false);
  }
}

async function stop(profile: Profile): Promise<void> {
  if (runtimes.isBusy(profile.id)) return;
  runtimes.setBusy(profile.id, true);
  try {
    const result = await backend.stopProfile(profile.id);
    if (!result.ok) app.toast("error", "停止失败", result.message);
  } catch (err) {
    app.toast("error", "停止失败", errorMessage(err));
  } finally {
    runtimes.setBusy(profile.id, false);
  }
}

async function restart(profile: Profile): Promise<void> {
  if (runtimes.isBusy(profile.id)) return;
  runtimes.setBusy(profile.id, true);
  try {
    const result = await backend.restartProfile(profile.id);
    if (!result.ok) app.toast("error", "重启失败", result.message);
  } catch (err) {
    app.toast("error", "重启失败", errorMessage(err));
  } finally {
    runtimes.setBusy(profile.id, false);
  }
}

async function startAll(): Promise<void> {
  if (batchLocked.value || !canStart.value) return;
  globalBusy.value = true;
  try {
    const results = await backend.startAll();
    const failed = results.filter((r) => !r.ok);
    if (failed.length) {
      app.toast(
        "warn",
        failed.length > 1
          ? failed.length + " 个连接启动失败"
          : "部分连接启动失败",
        failed[0].message,
      );
    } else app.toast("success", "已启动全部连接");
  } catch (err) {
    app.toast("error", "启动全部失败", errorMessage(err));
  } finally {
    globalBusy.value = false;
  }
}

function requestStopAll(): void {
  if (batchLocked.value || runtimes.runningCount === 0) return;
  stopAllOpen.value = true;
}

async function stopAll(): Promise<void> {
  if (globalBusy.value) return;
  stopAllOpen.value = false;
  globalBusy.value = true;
  try {
    const results = await backend.stopAll();
    const failed = results.filter((r) => !r.ok);
    if (failed.length) {
      app.toast(
        "warn",
        failed.length > 1
          ? failed.length + " 个连接停止失败"
          : "部分连接停止失败",
        failed[0].message,
      );
    } else app.toast("success", "已停止全部连接");
  } catch (err) {
    app.toast("error", "停止全部失败", errorMessage(err));
  } finally {
    globalBusy.value = false;
  }
}

function dismissUpdateBanner(): void {
  dismissedUpdate.value = updateLabel.value || "1";
  if (typeof window !== "undefined") {
    window.sessionStorage.setItem(
      "npc_dismissed_update",
      dismissedUpdate.value,
    );
  }
}

function edit(profile: Profile): void {
  profiles.dashboardDetailId = profile.id;
  profiles.select(profile.id);
  void router.push({ name: "profiles", query: { id: profile.id } });
}

function openLogs(profile: Profile): void {
  profiles.select(profile.id);
  void router.push({ name: "logs", query: { profile: profile.id } });
}

function openErrorLogs(profile: Profile): void {
  profiles.select(profile.id);
  void router.push({
    name: "logs",
    query: { profile: profile.id, level: "error" },
  });
}

function openAlertLogs(entry: { profileId?: string; level: string }): void {
  if (!entry.profileId) return;
  void router.push({
    name: "logs",
    query: {
      profile: entry.profileId,
      level: isErrorLevel(entry.level) ? "error" : "warn",
    },
  });
}

function newProfile(): void {
  profiles.select("");
  void router.push({ name: "profiles", query: { new: "1" } });
}

const updateLabel = computed(
  () => app.update.stagedVersion || app.update.latest?.version || "",
);
const updateBannerState = computed(() => app.update.state);
const updateProgress = computed(() => app.activeUpdateProgress);
const updateCanceling = computed(() => app.updateCanceling);
const updateTransferDeterminate = computed(
  () =>
    updateBannerState.value === "downloading" &&
    !updateCanceling.value &&
    (updateProgress.value?.total ?? 0) > 0 &&
    !(updateProgress.value?.stage || "").includes("校验") &&
    !(updateProgress.value?.stage || "").includes("解压"),
);
const updateBannerSpeed = computed(() =>
  !updateCanceling.value &&
  !(updateProgress.value?.stage || "").includes("校验") &&
  !(updateProgress.value?.stage || "").includes("解压")
    ? formatSpeed(updateProgress.value?.bytesPerSec)
    : "",
);
const updateBannerEta = computed(() =>
  updateTransferDeterminate.value
    ? formatEta(
        updateProgress.value?.received,
        updateProgress.value?.total,
        updateProgress.value?.bytesPerSec,
      )
    : "",
);
const canDirectDownload = computed(() => app.canDownloadUpdate);
const showUpdateBanner = computed(() => {
  if (
    updateBannerState.value === "downloading" ||
    updateBannerState.value === "ready" ||
    updateBannerState.value === "applying"
  ) {
    return true;
  }
  return (
    updateBannerState.value === "available" &&
    dismissedUpdate.value !== (updateLabel.value || "1")
  );
});

const applyUpdateNeedsStop = computed(
  () => runtimes.runningCount > 0 || applyBackendRequiresStop.value,
);
const applyUpdateSubtitle = computed(() => {
  if (runtimes.runningCount > 0) {
    return "将先停止 " + runtimes.runningCount + " 个正在运行的连接。";
  }
  if (applyBackendRequiresStop.value) {
    return "检测到后台仍有运行中的连接，更新前将先停止它们。";
  }
  return "当前没有运行中的连接，将直接重启并安装更新。";
});

function closeApplyUpdateDialog(): void {
  applyUpdateOpen.value = false;
  applyBackendRequiresStop.value = false;
}

function requestApplyUpdate(): void {
  if (runtimes.runningCount > 0) {
    applyBackendRequiresStop.value = false;
    applyUpdateOpen.value = true;
    return;
  }
  void app.applyUpdate(false, () => {
    applyBackendRequiresStop.value = true;
    applyUpdateOpen.value = true;
  });
}

async function confirmApplyUpdate(): Promise<void> {
  const stopAll = applyUpdateNeedsStop.value;
  closeApplyUpdateDialog();
  await app.applyUpdate(stopAll, () => {
    applyBackendRequiresStop.value = true;
    applyUpdateOpen.value = true;
  });
}
</script>

<template>
  <div class="dashboard-shell">
    <div class="dashboard-list">
      <header class="dashboard-bar">
        <h1>
          <span>总览</span><span class="divider-mark" aria-hidden="true">/</span
          >{{ statusLabel }}
        </h1>
        <div v-if="profiles.items.length" class="row grow tools">
          <div class="search-field">
            <label for="connection-search" class="search-icon">
              <Search :size="15" aria-hidden="true" />
            </label>
            <input
              id="connection-search"
              ref="searchInput"
              v-model="query"
              type="search"
              aria-label="搜索连接"
              aria-keyshortcuts="/ Meta+f Control+f"
              placeholder="搜索连接…"
            />
            <button
              v-if="query"
              type="button"
              class="clear-search"
              aria-label="清空搜索"
              @click="clearSearch"
            >
              <X :size="14" aria-hidden="true" />
            </button>
          </div>
          <button
            class="btn btn-ghost btn-icon btn-sm"
            type="button"
            :disabled="app.refreshing"
            aria-label="刷新全部连接状态"
            title="刷新全部连接状态"
            @click="app.refresh"
          >
            <RefreshCw :size="15" :class="{ 'spin-anim': app.refreshing }" />
          </button>
        </div>
      </header>
      <nav
        v-if="profiles.items.length"
        class="compact-filters"
        aria-label="按状态筛选连接"
      >
        <RouterLink
          v-for="filter in connectionFilters"
          :key="filter.key"
          :to="{
            name: 'dashboard',
            query: filter.key === 'all' ? {} : { status: filter.key },
          }"
          :class="{ active: statusFilter === filter.key }"
          :aria-current="statusFilter === filter.key ? 'true' : 'false'"
          >{{ filter.label }}</RouterLink
        >
      </nav>
      <div
        v-if="profiles.items.length && !app.binary"
        class="banner banner-warn"
      >
        <ShieldAlert :size="17" />
        <div class="banner-copy">
          <strong>尚未配置 npc 二进制</strong>
          <p>下载官方 npc 或选择一个本地文件，然后才能启动连接。</p>
        </div>
        <button
          class="btn btn-secondary btn-sm"
          type="button"
          @click="router.push('/settings')"
        >
          前往设置 <ArrowRight :size="13" />
        </button>
      </div>
      <div v-if="app.warnings.length" class="banner banner-warn">
        <TriangleAlert :size="17" />
        <div class="banner-copy">
          <strong>有需要留意的本地状态</strong>
          <p v-for="warning in app.warnings.slice(0, 2)" :key="warning">
            {{ warning }}
          </p>
        </div>
      </div>
      <template v-if="profiles.items.length">
        <section ref="listEl" class="connection-list" aria-label="连接清单">
          <ul
            v-if="visibleConnections.length"
            class="connection-items"
            role="list"
          >
            <ProfileCard
              v-for="{ profile, runtime } in visibleConnections"
              :key="profile.id"
              :profile="profile"
              :runtime="runtime"
              :now="now"
              :expanded="profiles.dashboardDetailId === profile.id"
              :busy="globalBusy || runtimes.isBusy(profile.id)"
              @toggle="toggleDetails(profile.id, $event)"
              @start="start(profile)"
              @stop="stop(profile)"
              @restart="restart(profile)"
              @edit="edit(profile)"
            >
              <ConnectionDetails
                :profile="profile"
                :runtime="runtime"
                :entries="logs.get(profile.id)"
                :now="now"
                :busy="globalBusy || runtimes.isBusy(profile.id)"
                @edit="edit(profile)"
                @restart="restart(profile)"
                @logs="openLogs(profile)"
                @error-logs="openErrorLogs(profile)"
              />
            </ProfileCard>
          </ul>
          <EmptyState
            v-else
            title="没有符合条件的连接"
            description="试试其他名称、服务器或连接状态。"
          >
            <template #icon><Cable :size="22" /></template>
            <template #actions
              ><button
                class="btn btn-secondary btn-sm"
                type="button"
                @click="clearFilters"
              >
                显示全部连接
              </button></template
            >
          </EmptyState>
          <div class="list-footer">
            <span>
              <template v-if="filtered">全部连接 · </template>
              {{ runtimes.onlineCount }} 个在线，{{ runtimes.errorCount }}
              个异常
            </span>
            <div class="row">
              <button
                class="text-link"
                type="button"
                :disabled="batchLocked || !canStart"
                title="启动所有未运行的连接，不受筛选影响"
                @click="startAll"
              >
                全部启动
              </button>
              <button
                class="text-link"
                type="button"
                :disabled="batchLocked || !runtimes.runningCount"
                title="停止所有运行中的连接，不受筛选影响"
                @click="requestStopAll"
              >
                全部停止
              </button>
            </div>
          </div>
        </section>
        <div class="list-actions">
          <span role="status">{{ visibleConnections.length }} 个连接</span>
          <div class="row wrap">
            <button
              class="btn btn-secondary btn-sm"
              type="button"
              :disabled="profiles.importCommitInFlight"
              @click="profiles.requestImportDialog"
            >
              <ScanLine :size="14" /> 导入命令
            </button>
            <button
              class="btn btn-primary btn-sm"
              type="button"
              @click="newProfile"
            >
              <Plus :size="14" /> 新建连接
            </button>
          </div>
        </div>
        <details v-if="alerts.length" class="activity-section">
          <summary>最近异常事件 · {{ alerts.length }}</summary>
          <div class="activity-list">
            <button
              v-for="entry in alerts"
              :key="entry.profileId + ':' + entry.seq"
              class="activity-item"
              type="button"
              @click="openAlertLogs(entry)"
            >
              <span class="activity-level" :class="'level-' + entry.level">
                {{ levelLabel(entry.level) }}
              </span>
              <span class="activity-name">{{
                profileName(entry.profileId)
              }}</span>
              <span class="activity-text ellipsis" :title="entry.text">{{
                entry.text
              }}</span>
              <span
                class="activity-time mono"
                :title="formatDateTime(entry.time)"
                >{{ relativeTime(entry.time, now) }}</span
              >
            </button>
          </div>
        </details>
      </template>
      <section v-else class="empty-import">
        <div class="spread wrap">
          <h2>添加第一个连接</h2>
          <button
            class="btn btn-secondary btn-sm"
            type="button"
            @click="newProfile"
          >
            <Plus :size="14" /> 手动新建
          </button>
        </div>
        <p class="muted">从 NPS 启动命令导入配置，也可以手动填写连接参数。</p>
        <CommandImport @imported="app.refresh" />
      </section>
      <div
        v-if="showUpdateBanner"
        class="banner"
        :class="
          updateBannerState === 'ready'
            ? 'banner-ready'
            : updateBannerState === 'downloading'
              ? 'banner-downloading'
              : 'banner-update'
        "
      >
        <div class="banner-mark" aria-hidden="true">
          <CheckCircle2 v-if="updateBannerState === 'ready'" :size="17" />
          <RotateCw
            v-else-if="updateBannerState === 'applying'"
            :size="17"
            class="spin-anim"
          />
          <Download v-else :size="17" />
        </div>

        <div class="banner-copy">
          <template v-if="updateBannerState === 'downloading'">
            <div class="banner-progress-head">
              <strong>
                正在更新至 v{{ updateLabel }} ·
                {{
                  updateCanceling
                    ? "正在取消"
                    : updateProgress?.stage || "下载更新"
                }}
              </strong>
              <span class="mono banner-percent">
                {{
                  updateCanceling
                    ? "取消中"
                    : updateTransferDeterminate
                      ? formatPercent(updateProgress?.percent)
                      : (updateProgress?.received ?? 0) > 0 &&
                          !(updateProgress?.stage || "").includes("校验") &&
                          !(updateProgress?.stage || "").includes("解压")
                        ? "下载中"
                        : updateProgress?.stage || "处理中"
                }}
              </span>
            </div>
            <ProgressBar
              :value="updateProgress?.percent || 0"
              :indeterminate="!updateTransferDeterminate"
              tone="accent"
              :height="6"
              label="客户端更新下载进度"
            />
            <p class="mono banner-telemetry">
              <span v-if="updateCanceling">正在取消下载并清理临时文件…</span>
              <span v-else-if="updateTransferDeterminate">
                {{ formatBytes(updateProgress?.received) }} /
                {{ formatBytes(updateProgress?.total) }}
              </span>
              <span v-else-if="(updateProgress?.received ?? 0) > 0">
                已下载 {{ formatBytes(updateProgress?.received) }}
              </span>
              <span v-else>{{ updateProgress?.stage || "准备下载…" }}</span>
              <span v-if="updateBannerSpeed"> · {{ updateBannerSpeed }}</span>
              <span v-if="updateBannerEta"> · {{ updateBannerEta }}</span>
            </p>
          </template>

          <template v-else-if="updateBannerState === 'ready'">
            <strong>v{{ updateLabel }} 已下载并校验完成</strong>
            <p>点击「重启并更新」即可完成安装并保留全部配置与日志。</p>
          </template>

          <template v-else-if="updateBannerState === 'applying'">
            <strong>正在应用 v{{ updateLabel }} 更新并准备重启…</strong>
            <ProgressBar
              indeterminate
              tone="warn"
              :height="5"
              label="正在应用更新"
            />
          </template>

          <template v-else>
            <div class="banner-title-row">
              <strong>发现客户端新版本</strong>
              <span class="badge badge-accent mono">v{{ updateLabel }}</span>
            </div>
            <p>
              当前版本 v{{ app.version
              }}<span v-if="app.update.latest?.assetSize">
                · 安装包 {{ formatBytes(app.update.latest.assetSize) }}</span
              >{{
                canDirectDownload
                  ? "，可直接应用内下载更新。"
                  : "，请查看详情或前往 GitHub 手动下载。"
              }}
            </p>
          </template>
        </div>

        <div class="banner-actions">
          <template v-if="updateBannerState === 'downloading'">
            <button
              class="btn btn-secondary btn-sm"
              type="button"
              @click="router.push('/settings')"
            >
              详情
            </button>
            <button
              class="btn btn-ghost btn-sm"
              type="button"
              :disabled="updateCanceling"
              @click="app.cancelUpdate"
            >
              <span v-if="updateCanceling" class="spinner" />
              <X v-else :size="13" aria-hidden="true" />
              {{ updateCanceling ? "取消中" : "取消" }}
            </button>
          </template>

          <template v-else-if="updateBannerState === 'ready'">
            <button
              class="btn btn-secondary btn-sm"
              type="button"
              @click="router.push('/settings')"
            >
              详情
            </button>
            <button
              class="btn btn-primary btn-sm"
              type="button"
              @click="requestApplyUpdate"
            >
              <RotateCw :size="13" aria-hidden="true" /> 重启并更新
            </button>
          </template>

          <template v-else-if="updateBannerState === 'available'">
            <button
              v-if="canDirectDownload"
              class="btn btn-secondary btn-sm"
              type="button"
              @click="app.downloadUpdate"
            >
              <Download :size="13" aria-hidden="true" /> 立即更新
            </button>
            <button
              class="btn btn-ghost btn-sm"
              type="button"
              @click="router.push('/settings')"
            >
              查看详情 <ArrowRight :size="13" aria-hidden="true" />
            </button>
            <button
              class="btn btn-ghost btn-sm btn-icon"
              type="button"
              aria-label="忽略此版本提示"
              title="忽略此版本提示"
              @click="dismissUpdateBanner"
            >
              <X :size="14" aria-hidden="true" />
            </button>
          </template>
        </div>
      </div>
      <footer class="dashboard-footer">
        <button
          type="button"
          class="text-link ellipsis"
          :title="app.appInfo?.dataDir"
          @click="app.openDataDir"
        >
          数据目录
        </button>
        <span
          >客户端 v{{ app.version }} · 上次刷新
          {{ formatTime(app.lastRefreshedAt) }}</span
        >
      </footer>
    </div>
    <ModalDialog
      :open="stopAllOpen"
      title="停止全部连接？"
      :subtitle="'当前有 ' + runtimes.runningCount + ' 个连接正在运行。'"
      width="420px"
      @close="stopAllOpen = false"
    >
      <p class="muted small">
        停止后所有正在运行的内网穿透隧道将立即断开，需要时可随时重新启动。
      </p>
      <template #footer>
        <button
          class="btn btn-ghost"
          type="button"
          @click="stopAllOpen = false"
        >
          取消
        </button>
        <button class="btn btn-danger" type="button" @click="stopAll">
          全部停止
        </button>
      </template>
    </ModalDialog>

    <ModalDialog
      :open="applyUpdateOpen"
      title="重启并安装更新"
      :subtitle="applyUpdateSubtitle"
      width="440px"
      @close="closeApplyUpdateDialog"
    >
      <p class="muted small">
        更新过程会替换应用文件并自动重启。如果替换失败，更新程序会尝试恢复旧版本。连接档案、密钥和日志都会保留。
      </p>
      <template #footer>
        <button
          class="btn btn-ghost"
          type="button"
          @click="closeApplyUpdateDialog"
        >
          稍后
        </button>
        <button
          class="btn btn-primary"
          type="button"
          @click="confirmApplyUpdate"
        >
          <RotateCw :size="14" aria-hidden="true" />
          {{ applyUpdateNeedsStop ? "停止连接并更新" : "重启并更新" }}
        </button>
      </template>
    </ModalDialog>
  </div>
</template>

<style scoped>
.dashboard-shell {
  min-height: 100%;
  max-width: 1280px;
  margin-inline: auto;
  display: flex;
  flex-direction: column;
}
.dashboard-list {
  min-width: 0;
  padding: 0 clamp(16px, 1.65vw, 26px) 24px;
  flex: 1;
  display: flex;
  flex-direction: column;
}
.dashboard-list > * {
  flex-shrink: 0;
}
.dashboard-bar,
.list-footer,
.list-actions,
.dashboard-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.dashboard-bar {
  min-height: 62px;
  flex-wrap: wrap;
  padding-block: 10px;
}
.dashboard-bar h1 {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
  font-weight: 600;
}
.dashboard-bar h1 span,
.list-actions,
.list-footer {
  color: var(--text-3);
  font-weight: 400;
}
.dashboard-bar .divider-mark {
  color: var(--text-4);
}
.tools {
  min-width: 150px;
  justify-content: flex-end;
  gap: 6px;
}
.search-field {
  display: flex;
  align-items: center;
  width: min(205px, 100%);
  height: 31px;
  min-width: 0;
  padding-inline: 9px;
  gap: 6px;
  color: var(--text-3);
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--surface);
}
.search-field:focus-within {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px var(--accent-soft);
}
.search-icon {
  display: inline-flex;
  flex: none;
  cursor: text;
}
.search-field input {
  flex: 1;
  min-width: 0;
  padding: 0;
  border: 0;
  outline: none;
  background: transparent;
  color: var(--text);
  font-size: 13px;
}
.search-field input::placeholder {
  color: var(--text-4);
}
.search-field input::-webkit-search-cancel-button {
  -webkit-appearance: none;
}
.clear-search {
  flex: none;
  display: grid;
  place-items: center;
  width: 24px;
  height: 24px;
  margin-right: -6px;
  padding: 0;
  color: var(--text-3);
  background: transparent;
  border: none;
  border-radius: 5px;
}
.clear-search:hover {
  color: var(--text);
  background: var(--surface-2);
}
.connection-list {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  overflow: hidden;
}
.connection-items {
  margin: 0;
  padding: 0;
  list-style: none;
}
.list-footer {
  flex-wrap: wrap;
  padding: 11px 18px;
  min-height: 49px;
  font-size: 13px;
}
.list-footer .row {
  gap: 18px;
}
.list-actions {
  margin: 16px 0;
  flex-wrap: wrap;
  font-size: 13px;
}
.text-link {
  background: none;
  padding: 4px 0;
  border: 0;
  font-size: 13px;
  color: var(--text-2);
}
.text-link:enabled:hover {
  color: var(--text);
  text-decoration: underline;
  text-underline-offset: 3px;
}
.text-link:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}
.activity-section {
  margin-bottom: 14px;
  font-size: 13px;
  color: var(--text-3);
}
.activity-section summary {
  width: fit-content;
  padding-block: 6px;
  cursor: pointer;
}
.activity-list {
  background: var(--surface);
  border-radius: var(--radius-md);
  padding: 0 12px;
  border: 1px solid var(--border);
}
.activity-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 10px 0;
  text-align: left;
  border: 0;
  border-bottom: 1px solid var(--border-soft);
  background: none;
  font-size: 12px;
}
.activity-item:last-child {
  border: 0;
}
.activity-item:hover {
  color: var(--text);
}
.activity-text {
  flex: 1;
  min-width: 0;
}
.activity-name {
  max-width: 25%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.level-error,
.level-fatal {
  color: var(--error);
}
.level-warn {
  color: var(--warn);
}
.dashboard-footer {
  flex-wrap: wrap;
  font-size: 12px;
  color: var(--text-3);
  margin-top: auto;
  padding-top: 12px;
  overflow-wrap: anywhere;
}
.dashboard-footer button {
  color: inherit;
  font-size: inherit;
}
.empty-import {
  max-width: 760px;
  margin: 32px auto;
  display: grid;
  gap: 16px;
}
.empty-import h2 {
  font-size: 20px;
  font-weight: 620;
}
.compact-filters {
  display: none;
}
.banner {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 13px;
  padding: 12px 15px;
  margin-bottom: 16px;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--surface);
}

.banner-warn {
  border-color: var(--warn-border);
  background: var(--warn-soft);
  color: var(--warn);
}

.banner-update {
  color: var(--text-3);
}

.banner-downloading {
  border-color: var(--border-strong);
  background: var(--surface);
  color: var(--accent);
  align-items: flex-start;
}

.banner-ready {
  border-color: var(--ok-border);
  background: var(--ok-soft);
  color: var(--ok);
}

.banner-mark {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  flex: none;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--surface-2);
  color: currentColor;
}

.banner-title-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.banner-copy {
  flex: 1 1 180px;
  min-width: 0;
  overflow-wrap: anywhere;
}

.banner-copy strong {
  color: var(--text);
  font-size: 13.5px;
  font-weight: 600;
}

.banner-copy p {
  margin-top: 3px;
  color: var(--text-2);
  font-size: 12px;
  line-height: 1.45;
  word-break: break-word;
}

.banner-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  max-width: 100%;
  flex: 0 1 auto;
}

.banner-progress-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 6px;
}

.banner-percent {
  color: var(--accent);
  font-size: 13px;
  font-weight: 600;
  white-space: nowrap;
}

.banner-copy p.banner-telemetry {
  margin-top: 6px;
  color: var(--text-3);
  font-size: 12px;
}
@media (max-width: 660px) {
  .compact-filters {
    display: flex;
    gap: 12px;
    overflow-x: auto;
    padding-block: 6px 12px;
  }
  .compact-filters a {
    flex: none;
    font-size: 12px;
    color: var(--text-3);
  }
  .compact-filters .active {
    color: var(--text);
    text-decoration: underline;
  }
  .dashboard-bar {
    gap: 6px;
  }
  .list-footer {
    padding-inline: 12px;
    font-size: 12px;
  }
  .list-footer .row {
    gap: 10px;
  }
}
</style>
