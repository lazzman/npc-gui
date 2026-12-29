<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRouter } from "vue-router";
import {
  ArrowRight,
  Cable,
  CheckCircle2,
  Download,
  Pencil,
  Plus,
  Power,
  RefreshCw,
  RotateCw,
  ShieldAlert,
  Square,
  TerminalSquare,
  TriangleAlert,
  X,
} from "lucide-vue-next";
import { useAppStore } from "@/stores/app";
import { useProfilesStore } from "@/stores/profiles";
import { useRuntimesStore } from "@/stores/runtimes";
import { useLogsStore } from "@/stores/logs";
import { useNow } from "@/composables/useNow";
import {
  activeState,
  connTypeLabel,
  errorRecoveryHint,
  formatBytes,
  formatDateTime,
  formatDuration,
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
import EmptyState from "@/components/ui/EmptyState.vue";
import ProgressBar from "@/components/ui/ProgressBar.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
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
const statusFilter = ref<"all" | "online" | "pending" | "error" | "stopped">("all");
const inspectedId = ref<string>("");
const inspectorEl = ref<HTMLElement | null>(null);
const dismissedUpdate = ref(
  typeof window !== "undefined"
    ? window.sessionStorage.getItem("npc_dismissed_update") || ""
    : "",
);

const sorted = computed<{ profile: Profile; runtime: RuntimeInfo }[]>(() => {
  return [...profiles.items]
    .map((profile) => ({ profile, runtime: runtimes.get(profile.id) }))
    .filter(({ runtime }) => {
      if (statusFilter.value === "online") return runtime.state === "online";
      if (statusFilter.value === "pending") {
        return activeState(runtime.state) && runtime.state !== "online";
      }
      if (statusFilter.value === "error") return runtime.state === "error";
      if (statusFilter.value === "stopped") {
        return !activeState(runtime.state) && runtime.state !== "error";
      }
      return true;
    })
    .sort((a, b) => {
      const ar = activeState(a.runtime.state) ? 0 : 1;
      const br = activeState(b.runtime.state) ? 0 : 1;
      if (ar !== br) return ar - br;
      return b.profile.updatedAt - a.profile.updatedAt;
    });
});

watch(
  sorted,
  (list) => {
    if (!list.length) {
      inspectedId.value = "";
      return;
    }
    if (!list.some((item) => item.profile.id === inspectedId.value)) {
      inspectedId.value = list[0].profile.id;
    }
  },
  { immediate: true },
);

const inspected = computed(() => {
  if (!sorted.value.length) return null;
  return (
    sorted.value.find((item) => item.profile.id === inspectedId.value) ??
    sorted.value[0]
  );
});

const inspectedLogs = computed(() => {
  if (!inspected.value) return [];
  return logs.get(inspected.value.profile.id).slice(-5);
});

const activeProtocols = computed(() => {
  const seen = new Set<string>();
  const list: { key: string; label: string }[] = [];
  for (const p of profiles.items) {
    const key = (p.connType || "auto").toLowerCase();
    if (seen.has(key)) continue;
    seen.add(key);
    list.push({ key, label: connTypeLabel(p.connType) });
  }
  return list;
});

const alerts = computed(() => logs.alerts.slice(-6).reverse());
const profileName = (id?: string) =>
  profiles.items.find((p) => p.id === id)?.name || "未知连接";

const firstErrorProfile = computed(
  () =>
    profiles.items.find((p) => runtimes.get(p.id).state === "error") ?? null,
);

const stoppedCount = computed(
  () =>
    profiles.items.filter((p) => {
      const state = runtimes.get(p.id).state;
      return state === "stopped" || (!activeState(state) && state !== "error");
    }).length,
);

const paddedOnline = computed(() =>
  String(runtimes.onlineCount).padStart(2, "0"),
);
const paddedTotal = computed(() =>
  String(profiles.items.length).padStart(2, "0"),
);

function selectRow(profileId: string): void {
  inspectedId.value = profileId;
  if (typeof window !== "undefined" && window.innerWidth <= 1140) {
    inspectorEl.value?.scrollIntoView({ behavior: "smooth", block: "nearest" });
  }
}

function focusDiagnostic(): void {
  if (runtimes.errorCount <= 0) return;
  statusFilter.value = statusFilter.value === "error" ? "all" : "error";
  if (firstErrorProfile.value) {
    inspectedId.value = firstErrorProfile.value.id;
  }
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
  if (globalBusy.value) return;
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
  if (globalBusy.value || runtimes.runningCount === 0) return;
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

function toggleFilter(next: "online" | "pending" | "error" | "stopped"): void {
  statusFilter.value = statusFilter.value === next ? "all" : next;
}

function dismissUpdateBanner(): void {
  dismissedUpdate.value = updateLabel.value || "1";
  if (typeof window !== "undefined") {
    window.sessionStorage.setItem("npc_dismissed_update", dismissedUpdate.value);
  }
}

function edit(profile: Profile): void {
  profiles.select(profile.id);
  void router.push({ name: "profiles", query: { id: profile.id } });
}

function openLogs(profile: Profile): void {
  void router.push({ name: "logs", query: { profile: profile.id } });
}

function openErrorLogs(profile: Profile): void {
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

function lastLogFor(id: string) {
  return logs.get(id).slice(-1)[0];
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
    <section
      v-if="profiles.items.length"
      class="headline-band"
      aria-label="连接运行状态概览"
    >
      <div class="headline-inner">
        <div class="hero-metric">
          <div class="metric-caption">运行中通道</div>
          <div class="big-num mono">
            {{ paddedOnline }}<span>/ {{ paddedTotal }} 节点在线</span>
          </div>
          <div class="filter-strip" role="group" aria-label="按状态筛选连接">
            <button
              class="filter-tab"
              :class="{ active: statusFilter === 'all' }"
              :aria-pressed="statusFilter === 'all'"
              type="button"
              @click="statusFilter = 'all'"
            >
              全部 {{ profiles.items.length }}
            </button>
            <button
              class="filter-tab"
              :class="{ active: statusFilter === 'online' }"
              :aria-pressed="statusFilter === 'online'"
              type="button"
              @click="toggleFilter('online')"
            >
              在线 {{ runtimes.onlineCount }}
            </button>
            <button
              v-if="runtimes.pendingCount > 0"
              class="filter-tab"
              :class="{ active: statusFilter === 'pending' }"
              :aria-pressed="statusFilter === 'pending'"
              type="button"
              @click="toggleFilter('pending')"
            >
              连接中 {{ runtimes.pendingCount }}
            </button>
            <button
              v-if="runtimes.errorCount > 0"
              class="filter-tab is-err"
              :class="{ active: statusFilter === 'error' }"
              :aria-pressed="statusFilter === 'error'"
              type="button"
              @click="toggleFilter('error')"
            >
              异常 {{ runtimes.errorCount }}
            </button>
            <button
              v-if="stoppedCount > 0"
              class="filter-tab"
              :class="{ active: statusFilter === 'stopped' }"
              :aria-pressed="statusFilter === 'stopped'"
              type="button"
              @click="toggleFilter('stopped')"
            >
              已停止 {{ stoppedCount }}
            </button>
          </div>
        </div>

        <button
          class="band-col band-col-btn"
          type="button"
          :disabled="runtimes.errorCount === 0"
          :title="runtimes.errorCount > 0 ? '点击筛选异常连接' : undefined"
          @click="focusDiagnostic"
        >
          <span class="metric-caption">异常诊断</span>
          <span v-if="runtimes.errorCount > 0" class="band-val is-err">
            {{ runtimes.errorCount }} 项待处理
          </span>
          <span v-else class="band-val is-ok">全部通道稳定</span>
          <span class="band-meta ellipsis">
            {{
              firstErrorProfile
                ? firstErrorProfile.name +
                  " · " +
                  errorRecoveryHint(runtimes.get(firstErrorProfile.id).lastError)
                : "进程隔离运行，无阻塞告警"
            }}
          </span>
        </button>

        <button
          class="band-col band-col-btn"
          type="button"
          title="前往设置查看或更新 npc 核心"
          @click="router.push('/settings')"
        >
          <span class="metric-caption">本地内核</span>
          <span
            class="band-val mono"
            :class="app.binary ? 'is-ok' : 'is-err'"
          >
            {{ app.binary?.version ? "v" + app.binary.version : "未配置" }}
          </span>
          <span class="band-meta mono">
            {{ runtimes.runningCount }} 运行进程 · 累计重连 {{ runtimes.reconnects }}
          </span>
        </button>

        <div class="band-actions">
          <button
            class="btn btn-ghost btn-icon"
            type="button"
            :disabled="app.refreshing"
            aria-label="刷新全部连接状态"
            title="刷新全部连接状态"
            @click="app.refresh"
          >
            <RefreshCw :size="15" :class="{ 'spin-anim': app.refreshing }" />
          </button>
          <button
            class="btn btn-secondary"
            type="button"
            :disabled="globalBusy || runtimes.runningCount === 0"
            :title="
              runtimes.runningCount === 0
                ? '当前没有运行中的连接'
                : '停止全部正在运行的连接'
            "
            @click="requestStopAll"
          >
            <span v-if="globalBusy" class="spinner" />
            <Square v-else :size="13" /> 全部停止
          </button>
          <button
            class="btn btn-primary"
            type="button"
            :disabled="globalBusy || (stoppedCount === 0 && runtimes.errorCount === 0)"
            :title="
              stoppedCount === 0 && runtimes.errorCount === 0
                ? '全部连接已在运行'
                : '启动所有未运行的连接'
            "
            @click="startAll"
          >
            <span v-if="globalBusy" class="spinner" />
            <Power v-else :size="14" /> 全部启动
          </button>
        </div>
      </div>
    </section>

    <div class="page dashboard-body">
      <header v-if="!profiles.items.length" class="page-header">
        <div>
          <h1 class="page-title">添加第一个连接</h1>
          <p class="page-subtitle">
            从 NPS 启动命令一键导入配置，也可以手动填写连接参数。
          </p>
        </div>
        <div class="page-actions">
          <button class="btn btn-primary" type="button" @click="newProfile">
            <Plus :size="14" /> 手动新建
          </button>
        </div>
      </header>

      <div v-if="profiles.items.length && !app.binary" class="banner banner-warn">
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
          <CheckCircle2
            v-if="updateBannerState === 'ready'"
            :size="17"
          />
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
                {{ updateCanceling ? "正在取消" : updateProgress?.stage || "下载更新" }}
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
            <p>
              点击「重启并更新」即可完成安装并保留全部配置与日志。
            </p>
          </template>

          <template v-else-if="updateBannerState === 'applying'">
            <strong>正在应用 v{{ updateLabel }} 更新并准备重启…</strong>
            <ProgressBar indeterminate tone="warn" :height="5" label="正在应用更新" />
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
              class="btn btn-primary btn-sm"
              type="button"
              @click="app.downloadUpdate"
            >
              <Download :size="13" aria-hidden="true" /> 立即更新
            </button>
            <button
              class="btn btn-secondary btn-sm"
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

      <div v-if="app.warnings.length" class="banner banner-warn">
        <TriangleAlert :size="17" />
        <div class="banner-copy">
          <strong>有需要留意的本地状态</strong>
          <p v-for="warning in app.warnings.slice(0, 2)" :key="warning">
            {{ warning }}
          </p>
        </div>
      </div>

      <section v-if="!profiles.items.length" class="empty-import panel">
        <aside class="empty-import-index">
          <div class="empty-count mono">00</div>
          <strong>尚未建立隧道档案</strong>
          <p>
            每条连接拥有独立的 npc 进程、配置文件与实时日志流，互不干扰。直接粘贴 NPS 管理台启动命令即可解析。
          </p>
        </aside>
        <div class="empty-import-work">
          <CommandImport @imported="app.refresh" />
          <button class="btn btn-secondary" type="button" @click="newProfile">
            <Plus :size="14" /> 手动填写连接
          </button>
        </div>
      </section>

      <template v-else>
        <div class="dashboard-workspace">
          <div class="ledger-area">
            <section class="ledger-section">
              <div class="ledger-bar">
                <div class="ledger-title-group">
                  <h1 class="ledger-heading">隧道链路清册</h1>
                  <div
                    v-if="activeProtocols.length"
                    class="proto-legend mono"
                    aria-hidden="true"
                  >
                    <span v-for="proto in activeProtocols" :key="proto.key">
                      <i class="proto-bar" :class="'proto-' + proto.key" />{{ proto.label }}
                    </span>
                  </div>
                </div>
                <div class="row">
                  <button
                    class="btn btn-ink btn-sm"
                    type="button"
                    @click="newProfile"
                  >
                    <Plus :size="14" /> 新建连接
                  </button>
                </div>
              </div>

              <div v-if="sorted.length" class="ledger-rows">
                <ProfileCard
                  v-for="{ profile, runtime } in sorted"
                  :key="profile.id"
                  :profile="profile"
                  :runtime="runtime"
                  :last-log="lastLogFor(profile.id)"
                  :now="now"
                  :selected="inspected?.profile.id === profile.id"
                  :busy="runtimes.isBusy(profile.id)"
                  @select="selectRow(profile.id)"
                  @start="start(profile)"
                  @stop="stop(profile)"
                  @restart="restart(profile)"
                  @logs="openLogs(profile)"
                  @error-logs="openErrorLogs(profile)"
                  @edit="edit(profile)"
                />
              </div>

              <div v-else class="ledger-empty">
                <EmptyState
                  title="当前筛选下没有连接"
                  description="切换上方状态筛选，或点击顶栏「导入命令」添加新隧道。"
                >
                  <template #icon><Cable :size="21" /></template>
                  <template #actions>
                    <button
                      class="btn btn-secondary btn-sm"
                      type="button"
                      @click="statusFilter = 'all'"
                    >
                      显示全部连接
                    </button>
                  </template>
                </EmptyState>
              </div>
            </section>

            <section class="activity-section">
              <div class="activity-head">
                <div>
                  <h2 class="section-title">最近异常事件</h2>
                  <p class="section-desc">来自全部连接的警告与错误记录，点击直达对应错误日志。</p>
                </div>
              </div>

              <div v-if="alerts.length" class="activity-list">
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
                  <span class="activity-name">{{ profileName(entry.profileId) }}</span>
                  <span class="activity-text ellipsis" :title="entry.text">{{ entry.text }}</span>
                  <span
                    class="activity-time mono"
                    :title="formatDateTime(entry.time)"
                  >{{ relativeTime(entry.time, now) }}</span>
                </button>
              </div>
              <p v-else class="activity-quiet">
                暂无异常事件，所有连接运行平稳时会保持安静。
              </p>
            </section>
          </div>

          <aside ref="inspectorEl" class="inspector-area">
            <section v-if="inspected" class="inspector-body">
              <div class="inspector-head">
                <div class="inspector-title-row">
                  <h2 class="inspector-name ellipsis" :title="inspected.profile.name">
                    {{ inspected.profile.name || "未命名连接" }}
                  </h2>
                  <StatusBadge :state="inspected.runtime.state" compact />
                </div>
                <div class="inspector-actions">
                  <button
                    class="btn btn-secondary btn-sm"
                    type="button"
                    @click="edit(inspected.profile)"
                  >
                    <Pencil :size="12" /> 编辑配置
                  </button>
                  <button
                    v-if="activeState(inspected.runtime.state)"
                    class="btn btn-secondary btn-sm"
                    type="button"
                    :disabled="runtimes.isBusy(inspected.profile.id)"
                    @click="restart(inspected.profile)"
                  >
                    <span v-if="runtimes.isBusy(inspected.profile.id)" class="spinner" />
                    <RotateCw v-else :size="12" /> 重启
                  </button>
                  <button
                    class="btn btn-ghost btn-sm"
                    type="button"
                    @click="openLogs(inspected.profile)"
                  >
                    <TerminalSquare :size="12" /> 完整日志
                  </button>
                </div>
              </div>

              <dl class="inspector-kv">
                <dt>连接地址</dt>
                <dd class="mono ellipsis" :title="inspected.profile.server">
                  {{ inspected.profile.server }}
                </dd>
                <dt>传输协议</dt>
                <dd class="mono">
                  {{ connTypeLabel(inspected.profile.connType) }}
                  · {{ inspected.profile.autoReconnection ? "自动重连" : "手动重连" }}
                </dd>
                <dt>运行进程</dt>
                <dd class="mono">
                  {{
                    activeState(inspected.runtime.state)
                      ? "PID " +
                        (inspected.runtime.pid || "--") +
                        " · " +
                        formatDuration(inspected.runtime.startedAt, now)
                      : "未运行"
                  }}
                </dd>
                <dt>日志等级</dt>
                <dd class="mono">{{ inspected.profile.logLevel || "info" }}</dd>
              </dl>

              <div
                v-if="inspected.runtime.state === 'error' && inspected.runtime.lastError"
                class="inspector-alert"
              >
                <div class="inspector-alert-title">
                  <TriangleAlert :size="14" /> 异常排障建议
                </div>
                <p>{{ errorRecoveryHint(inspected.runtime.lastError) }}</p>
              </div>

              <div class="inspector-logs">
                <div class="inspector-logs-head">
                  <span>实时输出摘要（最新在底部）</span>
                  <button
                    class="text-link"
                    type="button"
                    @click="openLogs(inspected.profile)"
                  >
                    查看全部
                  </button>
                </div>
                <div v-if="inspectedLogs.length" class="mini-log-list mono">
                  <div
                    v-for="entry in inspectedLogs"
                    :key="entry.seq"
                    class="mini-log-line"
                    :class="{
                      'is-err': isErrorLevel(entry.level),
                      'is-warn': entry.level === 'warn',
                    }"
                  >
                    <span class="mini-log-time">{{ formatTime(entry.time) }}</span>
                    <span class="mini-log-text">{{ entry.text }}</span>
                  </div>
                </div>
                <p v-else class="mini-log-empty">
                  启动此连接后，最新 5 条日志会实时显示在这里。
                </p>
              </div>
            </section>
          </aside>
        </div>

        <footer class="dashboard-footer" aria-label="本机运行环境信息">
          <div class="foot-item">
            <span>数据目录</span>
            <button
              class="meta-link mono ellipsis"
              type="button"
              :title="app.appInfo?.dataDir || ''"
              @click="app.openDataDir"
            >
              {{ app.appInfo?.dataDir || "..." }}
            </button>
          </div>
          <div class="foot-right">
            <span class="mono">客户端 v{{ app.version }}</span>
            <span class="foot-sep" aria-hidden="true">·</span>
            <span class="mono">上次刷新 {{ formatDateTime(app.lastRefreshedAt) }}</span>
          </div>
        </footer>
      </template>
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
  display: flex;
  flex-direction: column;
}

.headline-band {
  width: 100%;
  background: var(--bg-soft);
  border-bottom: 2px solid var(--border-strong);
}

.headline-inner {
  width: 100%;
  max-width: var(--content-max);
  margin: 0 auto;
  padding: 22px 32px 20px;
  display: grid;
  grid-template-columns: minmax(260px, 1.3fr) minmax(180px, 1fr) minmax(170px, 0.9fr) auto;
  align-items: end;
  gap: 20px;
}

.metric-caption {
  display: block;
  font-size: 12px;
  font-weight: 700;
  color: var(--text-3);
  margin-bottom: 6px;
}

.big-num {
  font-family: var(--font-display);
  font-size: 46px;
  font-weight: 800;
  line-height: 1;
  letter-spacing: -0.03em;
  color: var(--text);
}

.big-num span {
  font-family: var(--font-sans);
  font-size: 16px;
  font-weight: 600;
  color: var(--text-3);
  margin-left: 8px;
}

.filter-strip {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 12px;
}

.filter-tab {
  display: inline-flex;
  align-items: center;
  min-height: 28px;
  padding: 0 10px;
  border: 1.5px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--surface);
  color: var(--text-2);
  font-size: 12px;
  font-weight: 700;
}

.filter-tab:hover {
  border-color: var(--border-strong);
  color: var(--text);
}

.filter-tab.active {
  background: var(--ink);
  border-color: var(--ink);
  color: var(--ink-on);
}

.filter-tab.is-err {
  color: var(--error);
  border-color: var(--error-border);
  background: var(--error-soft);
}

.filter-tab.is-err.active {
  background: var(--error);
  border-color: var(--error);
  color: var(--accent-on);
}

.band-col {
  padding-left: 22px;
  border-left: 1.5px solid var(--border);
  min-width: 0;
}

.band-col-btn {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  text-align: left;
  border-top: 0;
  border-right: 0;
  border-bottom: 0;
  padding-top: 4px;
  padding-bottom: 4px;
  padding-right: 8px;
  background: transparent;
  color: inherit;
  border-radius: 0;
}

.band-col-btn:not(:disabled):hover .band-val {
  text-decoration: underline;
  text-underline-offset: 4px;
}

.band-col-btn:disabled {
  cursor: default;
}

.band-val {
  display: block;
  font-family: var(--font-display);
  font-size: 23px;
  font-weight: 800;
  line-height: 1.15;
}

.band-val.is-ok {
  color: var(--ok);
}

.band-val.is-err {
  color: var(--error);
}

.band-meta {
  display: block;
  max-width: 100%;
  margin-top: 5px;
  font-size: 12px;
  color: var(--text-3);
}

.band-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.spin-anim {
  animation: spin 0.75s linear infinite;
}

.dashboard-body {
  padding-top: 22px;
}

.dashboard-workspace {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 380px;
  border: 2px solid var(--border-strong);
  border-radius: var(--radius-md);
  background: var(--surface);
  overflow: hidden;
}

.ledger-area {
  min-width: 0;
  display: flex;
  flex-direction: column;
  border-right: 2px solid var(--border-strong);
}

.ledger-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  flex-wrap: wrap;
  padding: 14px 18px;
  background: var(--bg-soft);
  border-bottom: 1.5px solid var(--border-strong);
}

.ledger-title-group {
  display: flex;
  align-items: center;
  gap: 16px;
  flex-wrap: wrap;
}

.ledger-heading {
  font-family: var(--font-display);
  font-size: 16px;
  font-weight: 800;
  letter-spacing: -0.015em;
}

.proto-legend {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-3);
}

.proto-legend span {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.ledger-rows {
  display: flex;
  flex-direction: column;
}

.ledger-empty {
  padding: 16px;
}

.activity-section {
  border-top: 2px solid var(--border-strong);
  padding: 16px 18px 18px;
  background: var(--surface);
  flex: 1;
}

.activity-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}

.activity-quiet {
  font-size: 12.5px;
  color: var(--text-3);
  padding: 6px 0;
}

.inspector-area {
  display: flex;
  flex-direction: column;
  min-width: 0;
  background: var(--surface-2);
}

.inspector-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 18px 20px;
  flex: 1;
}

.inspector-head {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding-bottom: 12px;
  border-bottom: 1.5px solid var(--border);
}

.inspector-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.inspector-name {
  font-family: var(--font-display);
  font-size: 18px;
  font-weight: 800;
  min-width: 0;
}

.inspector-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.inspector-kv {
  display: grid;
  grid-template-columns: 74px minmax(0, 1fr);
  gap: 8px 12px;
  margin: 0;
  font-size: 12.5px;
}

.inspector-kv dt {
  color: var(--text-3);
  font-weight: 600;
}

.inspector-kv dd {
  margin: 0;
  font-weight: 600;
  color: var(--text);
}

.inspector-alert {
  padding: 11px 13px;
  border: 1.5px solid var(--error);
  border-radius: var(--radius-sm);
  background: var(--error-soft);
  color: var(--error);
}

.inspector-alert-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  font-weight: 800;
  margin-bottom: 4px;
}

.inspector-alert p {
  font-size: 12px;
  line-height: 1.5;
  color: var(--text);
}

.inspector-logs {
  border-top: 1.5px solid var(--border);
  padding: 12px 0 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.inspector-logs-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  font-weight: 700;
  color: var(--text-2);
}

.text-link {
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--accent);
  font-size: 12px;
  font-weight: 700;
}

.text-link:hover {
  text-decoration: underline;
}

.mini-log-list {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.mini-log-line {
  display: flex;
  gap: 8px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--text-2);
}

.mini-log-line.is-err {
  color: var(--error);
  font-weight: 600;
}

.mini-log-line.is-warn {
  color: var(--warn);
}

.mini-log-time {
  flex: none;
  color: var(--text-4);
}

.mini-log-text {
  min-width: 0;
  overflow-wrap: anywhere;
}

.mini-log-empty {
  font-size: 12px;
  color: var(--text-3);
  line-height: 1.5;
}

.dashboard-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 20px;
  margin-top: 14px;
  padding: 11px 16px;
  border: 1.5px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--bg-soft);
  color: var(--text-3);
  font-size: 12px;
}

.foot-item {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.foot-right {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.foot-sep {
  opacity: 0.5;
}

.banner {
  display: flex;
  align-items: center;
  gap: 13px;
  padding: 12px 15px;
  margin-bottom: 16px;
  border: 1.5px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--surface);
}

.banner-warn {
  border-color: var(--warn-border);
  background: var(--warn-soft);
  color: var(--warn);
}

.banner-update {
  border-color: var(--accent-border);
  background: var(--accent-soft);
  color: var(--accent);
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
  border: 1.5px solid currentColor;
  border-radius: var(--radius-sm);
  background: var(--surface);
  color: currentColor;
}

.banner-title-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.banner-copy {
  flex: 1;
  min-width: 0;
}

.banner-copy strong {
  color: var(--text);
  font-size: 13.5px;
  font-weight: 800;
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
  flex: none;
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
  font-weight: 800;
  white-space: nowrap;
}

.banner-copy p.banner-telemetry {
  margin-top: 6px;
  color: var(--text-3);
  font-size: 12px;
}

.empty-import {
  display: grid;
  grid-template-columns: 260px minmax(0, 1fr);
  min-height: calc(100vh - 208px);
  overflow: hidden;
}

.empty-import-index {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 28px 24px;
  background: #171614;
  color: #ffffff;
  border-right: 2px solid var(--border-strong);
}

.empty-count {
  font-family: var(--font-display);
  font-size: 54px;
  font-weight: 800;
  line-height: 1;
  color: #e5a01a;
}

.empty-import-index strong {
  font-size: 16px;
}

.empty-import-index p {
  margin-top: auto;
  color: #cfc8bc;
  font-size: 13px;
  line-height: 1.65;
}

.empty-import-work {
  display: flex;
  flex-direction: column;
  gap: 18px;
  padding: clamp(20px, 4vw, 40px);
  min-width: 0;
}

.empty-import-work > .btn-secondary {
  align-self: flex-start;
}

.activity-list {
  display: flex;
  flex-direction: column;
}

.activity-item {
  display: grid;
  grid-template-columns: 42px 92px minmax(0, 1fr) auto;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 9px 6px;
  border: 0;
  border-bottom: 1px solid var(--border-soft);
  border-radius: 0;
  background: transparent;
  color: var(--text);
  text-align: left;
  transition: background var(--speed) var(--ease);
}

.activity-item:last-child {
  border-bottom: 0;
}

.activity-item:hover {
  background: var(--surface-hover);
}

.activity-level {
  justify-self: start;
  padding: 1px 6px;
  border-radius: 2px;
  font-family: var(--font-mono);
  font-size: 11px;
  font-weight: 700;
  border: 1px solid var(--border);
}

.level-warn {
  color: var(--warn);
  border-color: var(--warn-border);
  background: var(--warn-soft);
}

.level-error,
.level-fatal,
.level-panic {
  color: var(--error);
  border-color: var(--error-border);
  background: var(--error-soft);
}

.activity-name {
  font-size: 12.5px;
  font-weight: 700;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.activity-text {
  font-size: 12.5px;
  color: var(--text-2);
  min-width: 0;
}

.activity-time {
  flex: none;
  font-size: 12px;
  color: var(--text-4);
}

.meta-link {
  max-width: 320px;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--text-2);
  font-size: 12px;
  text-align: left;
}

.meta-link:hover {
  color: var(--accent);
  text-decoration: underline;
}

@media (max-width: 1140px) {
  .headline-inner {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    align-items: start;
  }

  .band-col {
    padding-left: 0;
    border-left: 0;
  }

  .band-actions {
    grid-column: 1 / -1;
  }

  .dashboard-workspace {
    grid-template-columns: minmax(0, 1fr);
  }

  .ledger-area {
    border-right: 0;
    border-bottom: 2px solid var(--border-strong);
  }
}

@media (max-width: 760px) {
  .banner {
    flex-wrap: wrap;
    align-items: flex-start;
  }

  .banner-actions {
    width: 100%;
    justify-content: flex-end;
  }

  .headline-inner {
    padding: 16px;
    grid-template-columns: minmax(0, 1fr);
    gap: 14px;
  }

  .activity-item {
    grid-template-columns: 42px minmax(0, 1fr) auto;
    row-gap: 4px;
  }

  .activity-text {
    grid-column: 1 / -1;
    white-space: normal;
  }

  .big-num {
    font-size: 38px;
  }

  .empty-import {
    grid-template-columns: minmax(0, 1fr);
    min-height: 0;
  }

  .empty-import-index {
    display: none;
  }

  .empty-import-work {
    padding: 18px;
  }
}

@media (max-width: 560px) {
  .filter-tab {
    min-height: 38px;
    padding: 0 12px;
  }

  .meta-link {
    max-width: 220px;
  }
}
</style>
