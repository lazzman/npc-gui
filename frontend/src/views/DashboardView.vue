<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import {
  ArrowRight,
  Cable,
  CircleAlert,
  Download,
  Plus,
  Power,
  Radio,
  RefreshCw,
  ScanLine,
  ShieldAlert,
  Square,
  TriangleAlert,
} from "lucide-vue-next";
import { useAppStore } from "@/stores/app";
import { useProfilesStore } from "@/stores/profiles";
import { useRuntimesStore } from "@/stores/runtimes";
import { useLogsStore } from "@/stores/logs";
import { useNow } from "@/composables/useNow";
import {
  activeState,
  formatDateTime,
  isAlertLevel,
  relativeTime,
} from "@/lib/format";
import { backend, errorMessage } from "@/lib/backend";
import type { Profile, RuntimeInfo } from "@/lib/types";
import ProfileCard from "@/components/profiles/ProfileCard.vue";
import ImportCommandDialog from "@/components/profiles/ImportCommandDialog.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import CommandImport from "@/components/profiles/CommandImport.vue";

const app = useAppStore();
const profiles = useProfilesStore();
const runtimes = useRuntimesStore();
const logs = useLogsStore();
const router = useRouter();
const now = useNow();
const importOpen = ref(false);
const globalBusy = ref(false);

const sorted = computed<{ profile: Profile; runtime: RuntimeInfo }[]>(() => {
  return [...profiles.items]
    .map((profile) => ({ profile, runtime: runtimes.get(profile.id) }))
    .sort((a, b) => {
      const ar = activeState(a.runtime.state) ? 0 : 1;
      const br = activeState(b.runtime.state) ? 0 : 1;
      if (ar !== br) return ar - br;
      return b.profile.updatedAt - a.profile.updatedAt;
    });
});

const alerts = computed(() => logs.alerts.slice(-7).reverse());
const profileName = (id?: string) =>
  profiles.items.find((p) => p.id === id)?.name || "未知连接";

async function start(profile: Profile): Promise<void> {
  try {
    const result = await backend.startProfile(profile.id);
    if (!result.ok) app.toast("error", "启动失败", result.message);
  } catch (err) {
    app.toast("error", "启动失败", errorMessage(err));
  }
}

async function stop(profile: Profile): Promise<void> {
  try {
    const result = await backend.stopProfile(profile.id);
    if (!result.ok) app.toast("error", "停止失败", result.message);
  } catch (err) {
    app.toast("error", "停止失败", errorMessage(err));
  }
}

async function restart(profile: Profile): Promise<void> {
  try {
    const result = await backend.restartProfile(profile.id);
    if (!result.ok) app.toast("error", "重启失败", result.message);
  } catch (err) {
    app.toast("error", "重启失败", errorMessage(err));
  }
}

async function startAll(): Promise<void> {
  if (globalBusy.value) return;
  globalBusy.value = true;
  try {
    const results = await backend.startAll();
    const failed = results.filter((r) => !r.ok);
    if (failed.length) app.toast("warn", "部分连接启动失败", failed[0].message);
    else app.toast("success", "已启动全部连接");
  } catch (err) {
    app.toast("error", "启动全部失败", errorMessage(err));
  } finally {
    globalBusy.value = false;
  }
}

async function stopAll(): Promise<void> {
  if (globalBusy.value) return;
  globalBusy.value = true;
  try {
    const results = await backend.stopAll();
    const failed = results.filter((r) => !r.ok);
    if (failed.length) app.toast("warn", "部分连接停止失败", failed[0].message);
    else app.toast("success", "已停止全部连接");
  } catch (err) {
    app.toast("error", "停止全部失败", errorMessage(err));
  } finally {
    globalBusy.value = false;
  }
}

function edit(profile: Profile): void {
  profiles.select(profile.id);
  void router.push({ name: "profiles", query: { id: profile.id } });
}

function openLogs(profile: Profile): void {
  void router.push({ name: "logs", query: { profile: profile.id } });
}

function openLogsById(id?: string): void {
  if (!id) return;
  void router.push({ name: "logs", query: { profile: id } });
}

function newProfile(): void {
  profiles.select("");
  void router.push({ name: "profiles", query: { new: "1" } });
}

function lastLogFor(id: string) {
  return logs.get(id).slice(-1)[0];
}

const updateLabel = computed(() => app.update.latest?.version || "");
</script>

<template>
  <div class="page dashboard">
    <header class="page-header">
      <div>
        <h1 class="page-title">
          {{ profiles.items.length ? "连接总览" : "添加第一个连接" }}
        </h1>
        <p class="page-subtitle">
          {{
            profiles.items.length
              ? "查看 npc 进程、连接状态和最近事件。"
              : "从 NPS 启动命令导入配置，也可以手动新建连接。"
          }}
        </p>
      </div>
      <div class="page-actions">
        <button
          v-if="profiles.items.length"
          class="btn btn-secondary"
          type="button"
          :disabled="globalBusy"
          @click="stopAll"
        >
          <Square :size="13" /> 全部停止
        </button>
        <button
          v-if="profiles.items.length"
          class="btn btn-primary"
          type="button"
          :disabled="globalBusy"
          @click="startAll"
        >
          <Power :size="14" /> 全部启动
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
      v-if="profiles.items.length && app.updateAvailable"
      class="banner banner-update"
    >
      <Download :size="17" />
      <div class="banner-copy">
        <strong>发现客户端新版本 {{ updateLabel }}</strong>
        <p>当前版本 {{ app.version }}，可前往设置检查并更新。</p>
      </div>
      <button
        class="btn btn-secondary btn-sm"
        type="button"
        @click="router.push('/settings')"
      >
        查看更新 <ArrowRight :size="13" />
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

    <section v-if="!profiles.items.length" class="empty-import panel">
      <aside class="empty-import-index">
        <strong>全部连接</strong><span>0 个档案</span>
        <p>每条连接拥有独立的 npc 进程、配置和日志。</p>
      </aside>
      <div class="empty-import-work">
        <CommandImport @imported="app.refresh" /><button
          class="btn btn-ghost"
          type="button"
          @click="newProfile"
        >
          <Plus :size="14" /> 手动填写连接
        </button>
      </div>
    </section>

    <section
      v-else
      class="signal-summary"
      aria-label="本机到 NPS 服务端的连接状态"
    >
      <div class="signal-state">
        <StatusBadge
          :state="
            runtimes.onlineCount > 0
              ? 'online'
              : runtimes.runningCount > 0
                ? 'reconnecting'
                : 'stopped'
          "
        />
        <span>{{ runtimes.onlineCount }} 个连接在线</span>
      </div>
      <div class="signal-route" aria-label="本机 → NPS 服务端">
        <span>本机</span
        ><span class="route-track" aria-hidden="true"><Radio :size="14" /></span
        ><span>NPS 服务端</span>
      </div>
      <div class="signal-stats">
        <span class="signal-stat"
          ><strong class="mono">{{ runtimes.runningCount }}</strong
          ><span>运行进程</span></span
        >
        <span class="signal-stat"
          ><strong class="mono">{{ runtimes.reconnects }}</strong
          ><span>累计重连</span></span
        >
        <span class="signal-stat"
          ><strong class="mono">{{ app.binary?.version || "未配置" }}</strong
          ><span>npc 核心</span></span
        >
      </div>
    </section>

    <div v-if="profiles.items.length" class="dashboard-grid">
      <section class="profiles-area">
        <div class="section-head">
          <div>
            <h2 class="section-title">连接档案</h2>
            <p class="section-desc">
              双击卡片可以进入编辑，运行状态会实时更新。
            </p>
          </div>
          <div class="row">
            <button
              class="btn btn-ghost btn-sm"
              type="button"
              @click="importOpen = true"
            >
              <ScanLine :size="13" /> 导入命令
            </button>
            <button
              class="btn btn-secondary btn-sm"
              type="button"
              @click="newProfile"
            >
              <Plus :size="14" /> 新建
            </button>
          </div>
        </div>

        <div v-if="sorted.length" class="profile-grid">
          <ProfileCard
            v-for="{ profile, runtime } in sorted"
            :key="profile.id"
            :profile="profile"
            :runtime="runtime"
            :last-log="lastLogFor(profile.id)"
            :now="now"
            @start="start(profile)"
            @stop="stop(profile)"
            @restart="restart(profile)"
            @logs="openLogs(profile)"
            @edit="edit(profile)"
          />
        </div>

        <div v-else class="panel">
          <EmptyState
            title="还没有连接档案"
            description="从 NPS 管理台复制启动命令，或手动创建一个连接。"
          >
            <template #icon><Cable :size="21" /></template>
            <template #actions>
              <button
                class="btn btn-secondary btn-sm"
                type="button"
                @click="importOpen = true"
              >
                <ScanLine :size="13" /> 导入命令
              </button>
              <button
                class="btn btn-primary btn-sm"
                type="button"
                @click="newProfile"
              >
                <Plus :size="14" /> 新建连接
              </button>
            </template>
          </EmptyState>
        </div>
      </section>

      <aside class="side-area">
        <section class="panel activity-panel">
          <div class="section-head">
            <div>
              <h2 class="section-title">最近事件</h2>
              <p class="section-desc">来自所有连接的警告与错误。</p>
            </div>
            <button
              class="btn btn-ghost btn-sm btn-icon"
              type="button"
              aria-label="刷新状态"
              @click="app.refresh"
            >
              <RefreshCw :size="14" />
            </button>
          </div>

          <div v-if="alerts.length" class="activity-list">
            <button
              v-for="entry in alerts"
              :key="entry.profileId + ':' + entry.seq"
              class="activity-item"
              type="button"
              @click="openLogsById(entry.profileId)"
            >
              <span class="activity-level" :class="'level-' + entry.level">
                {{ entry.level.toUpperCase().slice(0, 3) }}
              </span>
              <span class="activity-copy">
                <span class="activity-name">{{
                  profileName(entry.profileId)
                }}</span>
                <span class="activity-text">{{ entry.text }}</span>
              </span>
              <span class="activity-time mono">{{
                relativeTime(entry.time)
              }}</span>
            </button>
          </div>
          <EmptyState
            v-else
            title="暂无异常事件"
            description="连接稳定时这里会保持安静。"
          >
            <template #icon><CircleAlert :size="20" /></template>
          </EmptyState>
        </section>

        <section class="panel quick-panel">
          <div class="section-head">
            <div>
              <h2 class="section-title">快速开始</h2>
              <p class="section-desc">把服务端配置变成一条可用连接。</p>
            </div>
          </div>
          <div class="quick-actions">
            <button class="quick-item" type="button" @click="importOpen = true">
              <span class="quick-icon"><ScanLine :size="17" /></span>
              <span>
                <strong>粘贴 NPS 命令</strong>
                <small>自动拆分为独立配置</small>
              </span>
            </button>
            <button class="quick-item" type="button" @click="newProfile">
              <span class="quick-icon"><Plus :size="17" /></span>
              <span>
                <strong>手动新建连接</strong>
                <small>填写地址、vkey 与连接方式</small>
              </span>
            </button>
            <button
              class="quick-item"
              type="button"
              @click="router.push('/settings')"
            >
              <span class="quick-icon"><Download :size="17" /></span>
              <span>
                <strong>管理 npc 版本</strong>
                <small>{{
                  app.binary ? "当前 " + app.binary.version : "尚未安装 npc"
                }}</small>
              </span>
            </button>
          </div>
        </section>

        <section class="panel meta-panel">
          <div class="meta-row">
            <span>数据目录</span>
            <button
              class="meta-link mono ellipsis"
              type="button"
              @click="app.openDataDir"
            >
              {{ app.appInfo?.dataDir || "..." }}
            </button>
          </div>
          <div class="meta-row">
            <span>客户端版本</span>
            <span class="mono">v{{ app.version }}</span>
          </div>
          <div class="meta-row">
            <span>上次状态刷新</span>
            <span class="mono">{{ formatDateTime(now) }}</span>
          </div>
        </section>
      </aside>
    </div>

    <ImportCommandDialog
      :open="importOpen"
      @close="importOpen = false"
      @imported="app.refresh"
    />
  </div>
</template>

<style scoped>
.dashboard {
  max-width: 1520px;
}

.empty-import {
  display: grid;
  grid-template-columns: 220px minmax(0, 1fr);
  min-height: calc(100vh - 158px);
  overflow: hidden;
}
.empty-import-index {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 22px;
  background: var(--rail);
  border-right: 1px solid var(--border);
}
.empty-import-index strong {
  font-size: 15px;
}
.empty-import-index span {
  font-size: 13px;
  color: var(--text-3);
}
.empty-import-index p {
  margin-top: auto;
  color: var(--text-2);
  font-size: 13px;
  line-height: 1.65;
}
.empty-import-work {
  display: flex;
  flex-direction: column;
  gap: 18px;
  padding: clamp(20px, 4vw, 46px);
  min-width: 0;
}
@media (max-width: 760px) {
  .empty-import {
    grid-template-columns: 1fr;
    min-height: 0;
  }
  .empty-import-index {
    display: none;
  }
  .empty-import-work {
    padding: 20px;
  }
}

.banner {
  display: flex;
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
  border-color: var(--accent-border);
  background: var(--accent-2-soft);
  color: var(--accent-2);
}

.banner-copy {
  flex: 1;
  min-width: 0;
}

.banner-copy strong {
  font-size: 12.5px;
}

.banner-copy p {
  margin-top: 2px;
  color: var(--text-2);
  font-size: 12px;
  line-height: 1.45;
  word-break: break-word;
}

.signal-summary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 22px;
  padding: 14px 18px;
  margin-bottom: 20px;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--surface);
}

.signal-state {
  display: flex;
  align-items: center;
  gap: 9px;
  min-width: 205px;
  font-size: 13px;
  font-weight: 550;
}

.signal-route {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: 1;
  min-width: 190px;
  color: var(--text-2);
  font-size: 12px;
  white-space: nowrap;
}

.route-track {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 1;
  min-width: 30px;
  color: var(--accent);
}

.route-track::before,
.route-track::after {
  content: "";
  flex: 1;
  height: 1px;
  background: var(--border-strong);
}

.signal-stats {
  display: flex;
  align-items: center;
  gap: 20px;
}
.signal-stat {
  display: flex;
  align-items: baseline;
  gap: 7px;
  color: var(--text-3);
  font-size: 12px;
  white-space: nowrap;
}
.signal-stat strong {
  color: var(--text);
  font-size: 14px;
  font-weight: 600;
}

@media (max-width: 1020px) {
  .signal-summary {
    flex-wrap: wrap;
    gap: 12px 20px;
  }
  .signal-state {
    min-width: auto;
  }
  .signal-route {
    order: 3;
    flex-basis: 100%;
  }
  .signal-stats {
    margin-left: auto;
  }
}

.signal-stat + .signal-stat {
  border-left: 1px solid var(--border);
  padding-left: 18px;
}

@media (max-width: 720px) {
  .signal-summary {
    align-items: flex-start;
    flex-direction: column;
    padding: 14px;
  }
  .signal-route {
    order: 0;
    width: 100%;
    min-width: 0;
  }
  .signal-stats {
    width: 100%;
    margin: 0;
    justify-content: space-between;
    gap: 8px;
  }
  .signal-stat + .signal-stat {
    padding-left: 10px;
  }
  .signal-stat {
    white-space: normal;
    flex-wrap: wrap;
    gap: 4px;
  }
}

.dashboard-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.55fr) minmax(310px, 0.75fr);
  gap: 22px;
  align-items: start;
}

.profiles-area {
  min-width: 0;
}

.profile-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 13px;
}

.side-area {
  display: flex;
  flex-direction: column;
  gap: 16px;
  position: sticky;
  top: 0;
}

.activity-panel {
  padding: 17px;
}

.activity-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.activity-item {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  width: 100%;
  padding: 8px 6px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--text);
  text-align: left;
}

.activity-item:hover {
  background: var(--surface-2);
}

.activity-level {
  flex: none;
  margin-top: 2px;
  padding: 1px 4px;
  border-radius: 3px;
  font-family: var(--font-mono);
  font-size: 12px;
  background: var(--surface-3);
  color: var(--text-3);
}

.level-warn {
  color: var(--warn);
  background: var(--warn-soft);
}

.level-error,
.level-fatal,
.level-panic {
  color: var(--error);
  background: var(--error-soft);
}

.activity-copy {
  min-width: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.activity-name {
  color: var(--text-2);
  font-size: 12px;
}

.activity-text {
  color: var(--text-3);
  font-size: 12px;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.activity-time {
  flex: none;
  color: var(--text-4);
  font-size: 12px;
  margin-top: 2px;
}

.quick-panel {
  padding: 17px;
}

.quick-actions {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.quick-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 9px 7px;
  border: 1px solid transparent;
  border-radius: 7px;
  background: transparent;
  color: var(--text);
  text-align: left;
}

.quick-item:hover {
  background: var(--surface-2);
  border-color: var(--border-soft);
}

.quick-icon {
  display: grid;
  place-items: center;
  width: 31px;
  height: 31px;
  flex: none;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--bg-soft);
  color: var(--accent);
}

.quick-item span:last-child {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.quick-item strong {
  font-size: 12px;
  font-weight: 600;
}

.quick-item small {
  color: var(--text-3);
  font-size: 12px;
}

.meta-panel {
  padding: 13px 16px;
  display: flex;
  flex-direction: column;
  gap: 9px;
}

.meta-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  font-size: 12px;
  color: var(--text-3);
}

.meta-link {
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--text-3);
  font-size: 12px;
  max-width: 210px;
}

.meta-link:hover {
  color: var(--accent);
}

@media (max-width: 1240px) {
  .dashboard-grid {
    grid-template-columns: 1fr;
  }

  .side-area {
    position: static;
    display: grid;
    grid-template-columns: 1fr 1fr;
    align-items: start;
  }

  .meta-panel {
    grid-column: 1 / -1;
  }
}

@media (max-width: 980px) {
  .side-area {
    grid-template-columns: 1fr;
  }

  .meta-panel {
    grid-column: auto;
  }

  .profile-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 720px) {
}
</style>
