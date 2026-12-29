<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  Cable,
  Download,
  FileJson,
  Plus,
  ScanLine,
  Search,
  ShieldAlert,
  Trash2,
  X,
} from "lucide-vue-next";
import type { Profile, RuntimeInfo } from "@/lib/types";
import { emptyProfile } from "@/lib/types";
import { backend, errorMessage } from "@/lib/backend";
import { activeState } from "@/lib/format";
import { useAppStore } from "@/stores/app";
import { useProfilesStore } from "@/stores/profiles";
import { useRuntimesStore } from "@/stores/runtimes";
import ProfileEditor from "@/components/profiles/ProfileEditor.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import ModalDialog from "@/components/ui/ModalDialog.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import CommandImport from "@/components/profiles/CommandImport.vue";
import ImportCommandDialog from "@/components/profiles/ImportCommandDialog.vue";

const app = useAppStore();
const profiles = useProfilesStore();
const runtimes = useRuntimesStore();
const route = useRoute();
const router = useRouter();

const creating = ref(false);
const draft = ref<Profile>(emptyProfile());
const saving = ref(false);
const fieldErrors = ref<Record<string, string>>({});
const editorDirty = ref(false);
const editor = ref<InstanceType<typeof ProfileEditor> | null>(null);
const backupMenu = ref<HTMLDetailsElement | null>(null);
const importDialogOpen = ref(false);
const exportOpen = ref(false);
const exportIncludeSecrets = ref(false);
const exporting = ref(false);
const searchInput = ref<HTMLInputElement | null>(null);
const firstProfile = computed(() => !profiles.items.length && !creating.value);
const deleteTarget = ref<Profile | null>(null);
const discardOpen = ref(false);
const pendingSelectId = ref<string | null>(null);
const pendingCreate = ref(false);
let pendingRouteResolver: ((allow: boolean) => void) | null = null;

const current = computed<Profile>(() => {
  if (creating.value) return draft.value;
  return profiles.selected ?? emptyProfile();
});

const currentRuntime = computed<RuntimeInfo>(() => {
  if (creating.value)
    return {
      profileId: "",
      state: "stopped",
      reconnects: 0,
      pendingRestart: false,
    };
  return runtimes.get(profiles.selectedId);
});

const hasEditor = computed(() => creating.value || Boolean(profiles.selected));

function makeNewDraft(): Profile {
  const p = emptyProfile();
  p.name = "";
  p.logLevel = app.settings.defaultLogLevel || "info";
  p.autoReconnection = true;
  return p;
}

function requestCreate(): void {
  if (editorDirty.value) {
    pendingCreate.value = true;
    pendingSelectId.value = null;
    discardOpen.value = true;
    return;
  }
  startCreate();
}

function startCreate(): void {
  creating.value = true;
  draft.value = makeNewDraft();
  profiles.select("");
  fieldErrors.value = {};
  editorDirty.value = false;
  void router.replace({ name: "profiles", query: { new: "1" } });
}

function requestSelect(id: string): void {
  if (id === profiles.selectedId && !creating.value) return;
  if (editorDirty.value) {
    pendingSelectId.value = id;
    pendingCreate.value = false;
    discardOpen.value = true;
    return;
  }
  selectNow(id);
}

function selectNow(id: string): void {
  creating.value = false;
  draft.value = emptyProfile();
  profiles.select(id);
  fieldErrors.value = {};
  editorDirty.value = false;
  void router.replace({ name: "profiles", query: { id } });
}

function confirmDiscard(): void {
  discardOpen.value = false;
  editorDirty.value = false;
  if (pendingRouteResolver) {
    const resolve = pendingRouteResolver;
    pendingRouteResolver = null;
    resolve(true);
    return;
  }
  if (pendingCreate.value) {
    pendingCreate.value = false;
    startCreate();
    return;
  }
  if (pendingSelectId.value) {
    const id = pendingSelectId.value;
    pendingSelectId.value = null;
    selectNow(id);
  }
}

function cancelDiscard(): void {
  discardOpen.value = false;
  pendingSelectId.value = null;
  pendingCreate.value = false;
  if (pendingRouteResolver) {
    const resolve = pendingRouteResolver;
    pendingRouteResolver = null;
    resolve(false);
  }
}

const removeRouteGuard = router.beforeEach((to, from) => {
  if (from.name !== "profiles" || to.name === "profiles" || !editorDirty.value) {
    return true;
  }
  discardOpen.value = true;
  return new Promise<boolean>((resolve) => {
    pendingRouteResolver = resolve;
  });
});

function openLogs(): void {
  if (!profiles.selected) return;
  void router.push({ name: "logs", query: { profile: profiles.selected.id } });
}

function closeBackupMenu(): void {
  if (backupMenu.value) backupMenu.value.open = false;
}

function openImportDialog(): void {
  closeBackupMenu();
  importDialogOpen.value = true;
}

function openExportDialog(): void {
  closeBackupMenu();
  exportIncludeSecrets.value = false;
  exportOpen.value = true;
}

async function confirmExportProfiles(): Promise<void> {
  if (exporting.value || !profiles.items.length) return;
  exporting.value = true;
  try {
    const result = await backend.exportProfiles(
      profiles.items.map((p) => p.id),
      exportIncludeSecrets.value,
    );
    exportOpen.value = false;
    if (result.result.ok) {
      app.toast("success", "档案已导出", result.value);
    } else {
      app.toast("info", "导出", result.result.message);
    }
  } catch (err) {
    app.toast("error", "导出失败", errorMessage(err));
  } finally {
    exporting.value = false;
  }
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key === "Escape" && backupMenu.value?.open) {
    backupMenu.value.open = false;
    return;
  }
  const target = event.target as HTMLElement | null;
  if (
    event.key === "Escape" &&
    target === searchInput.value &&
    profiles.search
  ) {
    profiles.search = "";
    return;
  }
  const typing = Boolean(
    target &&
      (target.tagName === "INPUT" ||
        target.tagName === "TEXTAREA" ||
        target.tagName === "SELECT" ||
        target.isContentEditable),
  );
  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "f") {
    if (searchInput.value) {
      event.preventDefault();
      searchInput.value.focus();
      searchInput.value.select();
    }
    return;
  }
  if (!typing && event.key === "/" && searchInput.value) {
    event.preventDefault();
    searchInput.value.focus();
  }
}

function onPointerDown(event: PointerEvent): void {
  if (!backupMenu.value?.open) return;
  const target = event.target as Node | null;
  if (target && !backupMenu.value.contains(target)) {
    backupMenu.value.open = false;
  }
}

function onDirty(value: boolean): void {
  editorDirty.value = value;
}

async function save(profile: Profile): Promise<void> {
  if (saving.value) return;
  saving.value = true;
  fieldErrors.value = {};
  try {
    const result = await profiles.save(profile);
    if (result.result.ok) {
      const wasCreating = creating.value;
      creating.value = false;
      draft.value = emptyProfile();
      app.toast("success", "已保存连接", result.profile.name);
      editorDirty.value = false;
      if (!wasCreating) {
        editor.value?.markSaved(result.profile);
      }
      await router.replace({
        name: "profiles",
        query: { id: result.profile.id },
      });
      if (result.pendingRestart)
        app.toast("warn", "配置已保存", "重启该连接后生效");
    } else {
      fieldErrors.value = result.result.fieldErrors ?? {};
      app.toast("error", "保存失败", result.result.message);
    }
  } catch (err) {
    app.toast("error", "保存失败", errorMessage(err));
  } finally {
    saving.value = false;
  }
}

async function duplicate(): Promise<void> {
  const source = profiles.selected;
  if (!source) return;
  try {
    const result = await profiles.duplicate(source.id);
    if (result.result.ok) {
      app.toast("success", "已复制连接", result.profile.name);
      selectNow(result.profile.id);
    } else {
      app.toast("error", "复制失败", result.result.message);
    }
  } catch (err) {
    app.toast("error", "复制失败", errorMessage(err));
  }
}

function askDelete(): void {
  if (profiles.selected) deleteTarget.value = profiles.selected;
}

async function confirmDelete(): Promise<void> {
  if (!deleteTarget.value) return;
  const target = deleteTarget.value;
  deleteTarget.value = null;
  try {
    const result = await profiles.deleteProfile(target.id);
    if (result.ok) {
      app.toast("success", "已删除连接", target.name);
      editorDirty.value = false;
      const next = profiles.items[0];
      if (next) selectNow(next.id);
      else {
        creating.value = false;
        profiles.select("");
        void router.replace({ name: "profiles" });
      }
    } else {
      app.toast("error", "删除失败", result.message);
    }
  } catch (err) {
    app.toast("error", "删除失败", errorMessage(err));
  }
}

async function importFromFile(): Promise<void> {
  closeBackupMenu();
  try {
    const result = await profiles.importFromFile();
    if (result.result.ok) {
      app.toast(
        "success",
        "已导入 " + result.profiles.length + " 个连接",
        result.result.warnings?.join("；"),
      );
      if (result.profiles[0]) requestSelect(result.profiles[0].id);
    } else {
      app.toast("error", "导入失败", result.result.message);
    }
  } catch (err) {
    app.toast("error", "导入失败", errorMessage(err));
  }
}

async function start(): Promise<void> {
  const id = profiles.selected?.id;
  if (!id || runtimes.isBusy(id)) return;
  runtimes.setBusy(id, true);
  try {
    const result = await backend.startProfile(id);
    if (!result.ok) app.toast("error", "启动失败", result.message);
  } catch (err) {
    app.toast("error", "启动失败", errorMessage(err));
  } finally {
    runtimes.setBusy(id, false);
  }
}

async function stop(): Promise<void> {
  const id = profiles.selected?.id;
  if (!id || runtimes.isBusy(id)) return;
  runtimes.setBusy(id, true);
  try {
    const result = await backend.stopProfile(id);
    if (!result.ok) app.toast("error", "停止失败", result.message);
  } catch (err) {
    app.toast("error", "停止失败", errorMessage(err));
  } finally {
    runtimes.setBusy(id, false);
  }
}

async function restart(): Promise<void> {
  const id = profiles.selected?.id;
  if (!id || runtimes.isBusy(id)) return;
  runtimes.setBusy(id, true);
  try {
    const result = await backend.restartProfile(id);
    if (!result.ok) app.toast("error", "重启失败", result.message);
  } catch (err) {
    app.toast("error", "重启失败", errorMessage(err));
  } finally {
    runtimes.setBusy(id, false);
  }
}

async function exportConfig(): Promise<void> {
  if (!profiles.selected) return;
  try {
    const result = await backend.exportConfig(profiles.selected.id);
    if (result.result.ok)
      app.toast(
        "success",
        "配置已导出",
        [result.value, ...(result.result.warnings ?? [])]
          .filter(Boolean)
          .join("；"),
      );
    else app.toast("info", "导出", result.result.message);
  } catch (err) {
    app.toast("error", "导出失败", errorMessage(err));
  }
}

function importDone(id: string): void {
  importDialogOpen.value = false;
  if (!id) return;
  if (editorDirty.value) requestSelect(id);
  else selectNow(id);
}

function statusDot(id: string): string {
  const runtime = runtimes.get(id);
  if (runtime.state === "online") return "dot-online";
  if (runtime.state === "error") return "dot-error";
  if (activeState(runtime.state)) return "dot-warn";
  return "";
}

onMounted(() => {
  window.addEventListener("keydown", onKeydown);
  window.addEventListener("pointerdown", onPointerDown);
  const id = typeof route.query.id === "string" ? route.query.id : "";
  const isNew = route.query.new === "1";
  if (isNew) {
    startCreate();
    return;
  }
  if (id) {
    const found = profiles.items.find((p) => p.id === id);
    if (found) {
      profiles.select(id);
      return;
    }
  }
  if (!profiles.selectedId && profiles.items[0]) {
    profiles.select(profiles.items[0].id);
  }
});

onUnmounted(() => {
  removeRouteGuard();
  window.removeEventListener("keydown", onKeydown);
  window.removeEventListener("pointerdown", onPointerDown);
  if (pendingRouteResolver) {
    pendingRouteResolver(false);
    pendingRouteResolver = null;
  }
});

watch(
  () => profiles.importDialogSeq,
  () => {
    if (profiles.items.length) openImportDialog();
  },
);

watch(
  () => profiles.items.length,
  (length) => {
    if (!length) {
      importDialogOpen.value = false;
      creating.value = false;
      profiles.select("");
    }
  },
);
</script>

<template>
  <div class="page profiles-page">
    <header class="page-header">
      <div>
        <h1 class="page-title">连接档案</h1>
        <p class="page-subtitle">
          每个档案对应一个独立的 npc 进程和配置文件，可同时运行多个。
        </p>
      </div>
      <div class="page-actions">
        <details ref="backupMenu" class="backup-menu">
          <summary class="btn btn-ghost">
            <FileJson :size="14" /> 备份
          </summary>
          <div class="backup-popover">
            <button
              v-if="profiles.items.length"
              class="backup-item"
              type="button"
              :disabled="profiles.importCommitInFlight"
              @click="openImportDialog"
            >
              <ScanLine :size="14" /> 从启动命令导入
            </button>
            <button
              class="backup-item"
              type="button"
              :disabled="profiles.importCommitInFlight"
              @click="importFromFile"
            >
              <FileJson :size="14" /> 从 JSON 导入文件
            </button>
            <button
              v-if="profiles.items.length"
              class="backup-item"
              type="button"
              :disabled="profiles.importCommitInFlight"
              @click="openExportDialog"
            >
              <Download :size="14" /> 导出全部档案
            </button>
          </div>
        </details>
        <button
          class="btn btn-primary"
          type="button"
          :disabled="profiles.importCommitInFlight"
          @click="requestCreate"
        >
          <Plus :size="14" /> 新建连接
        </button>
      </div>
    </header>

    <div v-if="!app.binary" class="inline-banner">
      <ShieldAlert :size="15" />
      <span>尚未配置 npc，保存后仍无法启动。请先到设置中获取 npc。</span>
      <router-link to="/settings" class="banner-link">去设置</router-link>
    </div>

    <section
      v-show="firstProfile"
      id="command-import-panel"
      class="panel first-profile"
      aria-label="命令导入"
    >
      <aside class="first-profile-aside">
        <div class="first-profile-aside-head">
          <strong>全部连接</strong><span>0</span>
        </div>
        <label class="search-box first-search"
          ><Search :size="14" /><input
            class="search-input"
            placeholder="等待第一个连接"
            disabled
            aria-label="搜索连接"
        /></label>
        <div class="first-profile-aside-note">
          每条连接各自保存配置、运行状态和日志。
        </div>
      </aside>
      <div class="first-profile-editor">
        <div class="first-profile-heading">
          <div>
            <h2>添加第一个连接</h2>
            <p>从命令导入，或手动填写连接参数。</p>
          </div>
          <button
            class="btn btn-secondary"
            type="button"
            :disabled="profiles.importCommitInFlight"
            @click="requestCreate"
          >
            <Plus :size="14" /> 手动新建
          </button>
        </div>
        <CommandImport @imported="importDone" />
      </div>
    </section>

    <div v-if="profiles.items.length || creating" class="profiles-layout">
      <aside class="list-panel panel">
        <div class="list-head">
          <div class="search-box">
            <Search :size="14" />
            <input
              ref="searchInput"
              v-model="profiles.search"
              type="search"
              class="search-input"
              placeholder="搜索名称或地址 ( / )"
              aria-label="搜索连接"
            />
            <button
              v-if="profiles.search"
              class="clear-search"
              type="button"
              aria-label="清空搜索"
              @click="profiles.search = ''"
            >
              <X :size="13" />
            </button>
          </div>
          <span class="list-count mono">{{ profiles.filtered.length }}</span>
        </div>

        <div class="profile-list">
          <div v-if="creating" class="list-item active" aria-current="true">
            <span class="dot dot-warn" />
            <span class="list-copy">
              <span class="list-name">新建连接</span>
              <span class="list-server mono">草稿</span>
            </span>
            <span class="badge">未保存</span>
          </div>

          <button
            v-for="profile in profiles.filtered"
            :key="profile.id"
            class="list-item"
            :class="{ active: !creating && profile.id === profiles.selectedId }"
            :aria-current="!creating && profile.id === profiles.selectedId || undefined"
            type="button"
            @click="requestSelect(profile.id)"
          >
            <span class="dot" :class="statusDot(profile.id)" />
            <span class="list-copy">
              <span class="list-name" :title="profile.name">{{ profile.name || "未命名连接" }}</span>
              <span class="list-server mono" :title="profile.server">{{ profile.server }}</span>
            </span>
            <StatusBadge
              :state="runtimes.get(profile.id).state"
              :show-dot="false"
              compact
            />
          </button>

          <div
            v-if="!profiles.filtered.length && profiles.items.length"
            class="list-empty"
          >
            没有匹配的连接
          </div>
        </div>

        <div class="list-foot">
          <span class="hint"
            >{{ runtimes.onlineCount }} 在线 /
            {{ profiles.items.length }} 档案</span
          >
        </div>
      </aside>

      <section class="editor-panel panel">
        <ProfileEditor
          v-if="hasEditor"
          ref="editor"
          :key="creating ? 'new' : profiles.selectedId"
          :profile="current"
          :runtime="currentRuntime"
          :field-errors="fieldErrors"
          :saving="saving"
          :pending-restart="currentRuntime.pendingRestart"
          @save="save"
          @start="start"
          @stop="stop"
          @restart="restart"
          @logs="openLogs"
          @duplicate="duplicate"
          @delete="askDelete"
          @export-config="exportConfig"
          @dirty="onDirty"
          @clear-errors="fieldErrors = {}"
        />
        <EmptyState
          v-else
          title="选择一个连接"
          description="从左侧选择已保存的连接，或新建一个档案开始。"
        >
          <template #icon><Cable :size="21" /></template>
          <template #actions
            ><button
              class="btn btn-primary btn-sm"
              type="button"
              @click="requestCreate"
            >
              <Plus :size="14" /> 新建连接
            </button></template
          >
        </EmptyState>
      </section>
    </div>

    <ModalDialog
      :open="discardOpen"
      title="放弃未保存的更改？"
      subtitle="当前档案有尚未保存的修改。"
      width="420px"
      @close="cancelDiscard"
    >
      <p class="muted small">继续操作会丢失这些修改。</p>
      <template #footer>
        <button class="btn btn-ghost" type="button" @click="cancelDiscard">
          继续编辑
        </button>
        <button class="btn btn-danger" type="button" @click="confirmDiscard">
          放弃更改
        </button>
      </template>
    </ModalDialog>

    <ModalDialog
      :open="deleteTarget !== null"
      title="删除连接档案"
      :subtitle="deleteTarget?.name || ''"
      width="440px"
      @close="deleteTarget = null"
    >
      <div class="delete-warning">
        <Trash2 :size="18" />
        <p>
          将删除该档案的本地配置与生成文件。服务端的客户端记录不会自动删除。
        </p>
      </div>
      <template #footer>
        <button
          class="btn btn-ghost"
          type="button"
          @click="deleteTarget = null"
        >
          取消
        </button>
        <button class="btn btn-danger" type="button" @click="confirmDelete">
          删除
        </button>
      </template>
    </ModalDialog>
    <ImportCommandDialog
      :open="importDialogOpen"
      @close="importDialogOpen = false"
      @imported="importDone"
    />

    <ModalDialog
      :open="exportOpen"
      title="导出全部连接档案"
      :subtitle="'将导出当前 ' + profiles.items.length + ' 个档案为 JSON 文件。'"
      width="440px"
      @close="exportOpen = false"
    >
      <label class="export-option">
        <input v-model="exportIncludeSecrets" type="checkbox" />
        <span>
          <strong>包含密钥（vkey、准入密钥与密码）</strong>
          <small>默认脱敏导出；仅在迁移到受信任本机环境时勾选。</small>
        </span>
      </label>
      <template #footer>
        <button class="btn btn-ghost" type="button" @click="exportOpen = false">
          取消
        </button>
        <button
          class="btn btn-primary"
          type="button"
          :disabled="exporting"
          @click="confirmExportProfiles"
        >
          <span v-if="exporting" class="spinner" />
          {{ exporting ? "正在导出…" : "导出 JSON" }}
        </button>
      </template>
    </ModalDialog>
  </div>
</template>

<style scoped>
.profiles-page {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  overflow: hidden;
  padding-bottom: 20px;
}

.backup-menu {
  position: relative;
}

.backup-menu > summary {
  list-style: none;
}

.backup-menu > summary::-webkit-details-marker {
  display: none;
}

.backup-popover {
  position: absolute;
  right: 0;
  top: calc(100% + 6px);
  z-index: 20;
  min-width: 176px;
  padding: 5px;
  border: 1.5px solid var(--border-strong);
  border-radius: var(--radius-md);
  background: var(--surface);
  box-shadow: var(--shadow-md);
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.backup-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-height: 34px;
  padding: 0 10px;
  border: 0;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text);
  font-size: 13px;
  font-weight: 600;
  text-align: left;
  white-space: nowrap;
  transition: background var(--speed) var(--ease);
}

.backup-item:hover:not(:disabled) {
  background: var(--surface-2);
}

.backup-item:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.first-profile {
  display: grid;
  grid-template-columns: 248px minmax(0, 1fr);
  min-height: calc(100vh - 168px);
  overflow: hidden;
}
.first-profile-aside {
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 22px 18px;
  background: #171614;
  color: #fdfaf4;
  border-right: 2px solid var(--border-strong);
}
.first-profile-aside-head {
  display: flex;
  justify-content: space-between;
  font-weight: 800;
}
.first-profile-aside-head span {
  color: #e5a01a;
  font-weight: 700;
}
.first-search {
  opacity: 0.72;
  background: rgb(253 250 244 / 10%);
  border-color: rgb(253 250 244 / 24%);
  color: #cfc8bc;
}
.first-profile-aside-note {
  margin-top: auto;
  color: #cfc8bc;
  font-size: 12px;
  line-height: 1.7;
  padding-top: 16px;
  border-top: 1px solid rgb(253 250 244 / 18%);
}
.first-profile-editor {
  display: flex;
  flex-direction: column;
  gap: 22px;
  min-width: 0;
  padding: 26px clamp(18px, 3vw, 40px);
}
.first-profile-heading {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 14px;
  flex-wrap: wrap;
  padding-bottom: 18px;
  border-bottom: 1px solid var(--border);
}
.first-profile-heading h2 {
  font-size: 20px;
  font-weight: 650;
}
.first-profile-heading p {
  color: var(--text-2);
  margin-top: 5px;
  font-size: 13px;
}

.inline-banner {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 9px 12px;
  margin-bottom: 14px;
  border: 1px solid var(--warn-border);
  border-radius: var(--radius-sm);
  background: var(--warn-soft);
  color: var(--warn);
  font-size: 13px;
}

.inline-banner span {
  flex: 1;
}

.banner-link {
  color: var(--warn);
  font-weight: 600;
}

.profiles-layout {
  display: grid;
  grid-template-columns: 318px minmax(0, 1fr);
  gap: 14px;
  align-items: stretch;
  min-height: 0;
  flex: 1;
}

.list-panel {
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
}

.list-head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px;
  border-bottom: 1px solid var(--border-soft);
}

.search-box {
  display: flex;
  align-items: center;
  gap: 7px;
  flex: 1;
  min-width: 0;
  min-height: 34px;
  padding: 0 9px;
  border: 1.5px solid var(--control-border);
  border-radius: var(--radius-sm);
  background: var(--bg-soft);
  color: var(--text-3);
  transition:
    border-color var(--speed) var(--ease),
    box-shadow var(--speed) var(--ease);
}

.search-box:hover {
  border-color: var(--border-strong);
}

.search-box:focus-within {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.search-input {
  width: 100%;
  min-width: 0;
  height: 32px;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--text);
  font-size: 12px;
}

.clear-search {
  display: grid;
  place-items: center;
  width: 30px;
  height: 30px;
  flex: none;
  border: 0;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-3);
}

.clear-search:hover {
  background: var(--surface-hover);
  color: var(--text);
}

.search-input::-webkit-search-cancel-button {
  -webkit-appearance: none;
}

.list-count {
  color: var(--text-4);
  font-size: 12px;
  min-width: 20px;
  text-align: right;
}

.profile-list {
  flex: 1;
  overflow: auto;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0;
}

.list-item {
  display: flex;
  align-items: center;
  gap: 9px;
  width: 100%;
  padding: 11px 12px;
  border: 0;
  border-bottom: 1px solid var(--border-soft);
  border-radius: 0;
  background: transparent;
  color: var(--text);
  text-align: left;
  transition:
    background var(--speed) var(--ease),
    border-color var(--speed) var(--ease),
    color var(--speed) var(--ease);
}

.list-item:last-child {
  border-bottom: 0;
}

.list-item:hover {
  background: var(--surface-2);
}

.list-item.active {
  background: var(--selected-bg);
  color: var(--selected-text);
}

[data-theme="dark"] .list-item.active {
  outline: 1.5px solid var(--selected-border);
  outline-offset: -1.5px;
}

.list-item.active .list-server {
  color: var(--selected-muted);
}

.list-item > .dot {
  width: 7px;
  height: 7px;
  flex: none;
}

[data-theme="light"] .list-item.active > .dot {
  background: #c8c1b6;
}

[data-theme="light"] .list-item.active > .dot-online {
  background: #4ef0aa;
}

[data-theme="light"] .list-item.active > .dot-warn {
  background: #ffd15c;
}

[data-theme="light"] .list-item.active > .dot-error {
  background: #ff9c87;
}

[data-theme="light"] .list-item.active > .dot-info {
  background: #8ec5ff;
}

.list-copy {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  flex: 1;
}

.list-name {
  font-size: 14px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.list-server {
  color: var(--text-2);
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.list-item :deep(.status) {
  font-size: 12px;
  height: 22px;
  padding: 0 7px;
  border: 0;
  background: transparent;
}

[data-theme="light"] .list-item.active :deep(.status-ok) {
  color: #4ef0aa;
  border: 1px solid #4ef0aa;
}

[data-theme="light"] .list-item.active :deep(.status-error) {
  color: #ff9c87;
  border: 1px solid #ff9c87;
}

[data-theme="light"] .list-item.active :deep(.status-warn) {
  color: #ffd15c;
  border: 1px solid #ffd15c;
}

[data-theme="light"] .list-item.active :deep(.status-info) {
  color: #8ec5ff;
  border: 1px solid #8ec5ff;
}

[data-theme="light"] .list-item.active :deep(.status-muted) {
  color: #d6d0c4;
  border: 1px solid rgb(255 255 255 / 34%);
}

.export-option {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  cursor: pointer;
}

.export-option input {
  margin-top: 2px;
  width: 16px;
  height: 16px;
  accent-color: var(--accent);
}

.export-option span {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.export-option strong {
  font-size: 13px;
}

.export-option small {
  color: var(--text-3);
  font-size: 12px;
  line-height: 1.5;
}

.list-empty {
  padding: 36px 10px;
  text-align: center;
  color: var(--text-3);
  font-size: 13px;
}

.list-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 8px 12px;
  border-top: 1px solid var(--border-soft);
}

.editor-panel {
  min-width: 0;
  min-height: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.delete-warning {
  display: flex;
  gap: 11px;
  align-items: flex-start;
  color: var(--error);
}

.delete-warning p {
  color: var(--text-2);
  font-size: 12px;
  line-height: 1.55;
}

@media (max-width: 1100px) {
  .profiles-layout {
    grid-template-columns: 270px minmax(0, 1fr);
  }
}

@media (max-width: 860px) {
  .profiles-page {
    height: auto;
    overflow: visible;
  }

  .profiles-layout {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto 1fr;
  }

  .list-panel {
    max-height: 300px;
  }

  .profile-list {
    flex: 0 1 auto;
  }

  .editor-panel {
    max-height: none;
  }

  .first-profile {
    grid-template-columns: 1fr;
    min-height: auto;
  }

  .first-profile-aside {
    display: none;
  }

  .first-profile-editor {
    padding: 18px;
  }
}
</style>
