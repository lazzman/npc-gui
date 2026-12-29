import { computed, ref } from "vue";
import { defineStore } from "pinia";
import { backend, errorMessage } from "@/lib/backend";
import { compareSemver, isValidSha256 } from "@/lib/format";
import {
  readThemePreference,
  rememberThemePreference,
  normalizeTheme,
} from "@/lib/theme";
import type {
  AppInfo,
  BinaryInfo,
  BinaryResult,
  Bootstrap,
  OperationResult,
  Settings,
  UpdateProgress,
  UpdateStateInfo,
  Toast,
} from "@/lib/types";
import { useProfilesStore } from "./profiles";
import { useRuntimesStore } from "./runtimes";
import { useLogsStore } from "./logs";

const defaultSettings: Settings = {
  autoCheckUpdates: true,
  theme: readThemePreference(),
  locale: "zh-CN",
  defaultLogLevel: "info",
  maxLogLines: 5000,
  confirmOnQuit: true,
  logToDisk: true,
  launchAtLogin: false,
  trayEnabled: true,
  minimizeToTray: true,
  notifications: true,
};

export const useAppStore = defineStore("app", () => {
  const bootstrapped = ref(false);
  const loading = ref(true);
  const fatal = ref("");
  const appInfo = ref<AppInfo | null>(null);
  const settings = ref<Settings>({ ...defaultSettings });
  const themeOverride = ref<string | null>(null);
  const settingsSaving = ref(false);
  const refreshing = ref(false);
  type SettingsOp =
    | { mode: "full"; next: Settings }
    | { mode: "patch"; patch: Partial<Settings> };
  let queuedSettingsOp: SettingsOp | null = null;
  let queuedSettingsResolvers: Array<(res: OperationResult) => void> = [];
  let refreshPromise: Promise<void> | null = null;
  let refreshPending = false;
  const binary = ref<BinaryInfo | null>(null);
  const binaryCandidates = ref<BinaryInfo[]>([]);
  const binaryProgress = ref<UpdateProgress | null>(null);
  const binaryDownloading = ref(false);
  const update = ref<UpdateStateInfo>({ state: "idle", currentVersion: "dev" });
  const updateProgress = ref<UpdateProgress | null>(null);
  let lastUpdateSeq = 0;
  const warnings = ref<string[]>([]);
  const toasts = ref<Toast[]>([]);
  const closeRequest = ref<number | null>(null);
  const lastRefreshedAt = ref<number>(Date.now());
  const setupSkipped = ref(false);
  const firstRun = ref(false);
  const theme = computed(
    () => themeOverride.value || settings.value.theme || "system",
  );
  const version = computed(() => appInfo.value?.version || "dev");
  const updateAvailable = computed(
    () => update.value.state === "available" || update.value.state === "ready",
  );
  const updateReady = computed(() => update.value.state === "ready");
  const updateDownloading = computed(
    () => update.value.state === "downloading",
  );
  const updateCanceling = computed(
    () =>
      update.value.state === "downloading" &&
      Boolean(
        update.value.canceling ||
          (updateProgress.value || update.value.progress)?.stage === "正在取消",
      ),
  );
  const updateApplying = computed(() => update.value.state === "applying");
  const activeUpdateProgress = computed(
    () => updateProgress.value || update.value.progress || null,
  );
  const canDownloadUpdate = computed(() => {
    if (typeof update.value.canDownload === "boolean") {
      return update.value.canDownload;
    }
    if (
      update.value.state === "disabled" ||
      appInfo.value?.updateEnabled === false
    ) {
      return false;
    }
    const latest = update.value.latest;
    if (!latest?.version || !latest.assetName || !latest.downloadUrl) {
      return false;
    }
    if (!isValidSha256(latest.sha256)) return false;
    return compareSemver(latest.version, version.value) > 0;
  });
  const needsSetup = computed(() => {
    const profiles = useProfilesStore();
    return !binary.value?.path && profiles.items.length === 0;
  });

  let toastSeq = 0;
  const toastTimers = new Map<number, { timer: number | null; remaining: number; startedAt: number }>();

  function scheduleToastDismiss(id: number, delay: number): void {
    const timer = window.setTimeout(() => {
      toastTimers.delete(id);
      dismissToast(id);
    }, delay);
    toastTimers.set(id, { timer, remaining: delay, startedAt: Date.now() });
  }

  function toast(
    level: Toast["level"],
    message: string,
    detail?: string,
  ): void {
    const item: Toast = { id: ++toastSeq, level, message, detail };
    toasts.value = [...toasts.value, item];
    if (level !== "error") {
      scheduleToastDismiss(item.id, 4200);
    }
  }

  function pauseToast(id: number): void {
    const entry = toastTimers.get(id);
    if (!entry || entry.timer === null) return;
    window.clearTimeout(entry.timer);
    const elapsed = Date.now() - entry.startedAt;
    entry.remaining = Math.max(1500, entry.remaining - elapsed);
    entry.timer = null;
  }

  function resumeToast(id: number): void {
    const entry = toastTimers.get(id);
    if (!entry || entry.timer !== null) return;
    scheduleToastDismiss(id, entry.remaining);
  }

  function dismissToast(id: number): void {
    const entry = toastTimers.get(id);
    if (entry?.timer !== null && entry?.timer !== undefined) {
      window.clearTimeout(entry.timer);
    }
    toastTimers.delete(id);
    toasts.value = toasts.value.filter((t) => t.id !== id);
  }

  function clearToasts(): void {
    for (const entry of toastTimers.values()) {
      if (entry.timer !== null) window.clearTimeout(entry.timer);
    }
    toastTimers.clear();
    toasts.value = [];
  }

  function applyBootstrap(data: Bootstrap, clearThemePreview = true): void {
    lastRefreshedAt.value = Date.now();
    appInfo.value = data.app;
    settings.value = { ...defaultSettings, ...data.settings };
    settings.value.theme = normalizeTheme(settings.value.theme);
    if (clearThemePreview) themeOverride.value = null;
    rememberThemePreference(settings.value.theme);
    binary.value = data.binary ?? null;
    binaryCandidates.value = data.binaryCandidates ?? [];
    setUpdateState(data.update);
    warnings.value = data.warnings ?? [];
    firstRun.value = data.firstRun;
    useProfilesStore().setAll(data.profiles ?? []);
    useRuntimesStore().setAll(data.runtimes ?? []);
  }

  async function load(): Promise<void> {
    loading.value = true;
    fatal.value = "";
    try {
      const data = await backend.getBootstrap();
      applyBootstrap(data);
      if (data.lastUpdateResult?.message) {
        toast(
          data.lastUpdateResult.ok ? "success" : "warn",
          data.lastUpdateResult.message,
        );
      }
      const recent = await backend.getAllRecentLogs(400);
      useLogsStore().hydrate(recent);
      bootstrapped.value = true;
    } catch (err) {
      fatal.value = errorMessage(err);
    } finally {
      loading.value = false;
    }
  }

  async function refresh(): Promise<void> {
    if (refreshPromise) {
      refreshPending = true;
      return refreshPromise;
    }
    refreshing.value = true;
    const run = (async () => {
      try {
        do {
          refreshPending = false;
          try {
            const data = await backend.getBootstrap();
            applyBootstrap(data, false);
          } catch (err) {
            toast("error", "刷新状态失败", errorMessage(err));
          }
        } while (refreshPending);
      } finally {
        refreshing.value = false;
        refreshPromise = null;
      }
    })();
    refreshPromise = run;
    return run;
  }

  function enqueueSettingsOp(op: SettingsOp): Promise<OperationResult> {
    if (op.mode === "full") {
      queuedSettingsOp = { mode: "full", next: { ...op.next } };
    } else if (queuedSettingsOp?.mode === "full") {
      queuedSettingsOp = {
        mode: "full",
        next: { ...queuedSettingsOp.next, ...op.patch },
      };
    } else if (queuedSettingsOp?.mode === "patch") {
      queuedSettingsOp = {
        mode: "patch",
        patch: { ...queuedSettingsOp.patch, ...op.patch },
      };
    } else {
      queuedSettingsOp = { mode: "patch", patch: { ...op.patch } };
    }
    return new Promise<OperationResult>((resolve) => {
      queuedSettingsResolvers.push(resolve);
      if (!settingsSaving.value) {
        void drainSettingsQueue();
      }
    });
  }

  async function drainSettingsQueue(): Promise<void> {
    if (settingsSaving.value) return;
    settingsSaving.value = true;
    try {
      while (queuedSettingsOp) {
        const op = queuedSettingsOp;
        const resolvers = queuedSettingsResolvers;
        queuedSettingsOp = null;
        queuedSettingsResolvers = [];

        const batch: Settings =
          op.mode === "full"
            ? { ...op.next }
            : { ...settings.value, ...op.patch };

        let batchResult: OperationResult;
        try {
          const res = await backend.saveSettings(batch);
          if (res.result.ok) {
            settings.value = { ...res.settings };
            settings.value.theme = normalizeTheme(settings.value.theme);
            themeOverride.value = null;
            rememberThemePreference(settings.value.theme);
          }
          batchResult = res.result;
        } catch (err) {
          batchResult = { ok: false, message: errorMessage(err) };
        }

        if (!queuedSettingsOp) {
          settingsSaving.value = false;
        }
        for (const resolve of resolvers) resolve(batchResult);
      }
    } finally {
      settingsSaving.value = false;
    }
  }

  function patchSettings(patch: Partial<Settings>): Promise<OperationResult> {
    return enqueueSettingsOp({ mode: "patch", patch });
  }

  function saveSettings(next: Settings): Promise<OperationResult> {
    return enqueueSettingsOp({ mode: "full", next });
  }

  function previewTheme(mode: string): void {
    themeOverride.value = normalizeTheme(mode);
  }

  async function detectNpcBinaries(): Promise<BinaryInfo[]> {
    try {
      const items = await backend.detectNpcBinaries();
      binaryCandidates.value = items ?? [];
      return items ?? [];
    } catch (err) {
      toast("error", "检测 npc 失败", errorMessage(err));
      return [];
    }
  }

  function applyBinaryResult(
    res: BinaryResult,
    successMessage?: string,
  ): boolean {
    binaryCandidates.value = res.candidates ?? binaryCandidates.value;
    if (res.result.ok && res.binary) {
      binary.value = res.binary;
      if (successMessage) toast("success", successMessage, res.binary.version);
      return true;
    }
    if (!res.result.ok && res.result.message)
      toast("error", "npc 配置失败", res.result.message);
    return false;
  }

  async function pickNpcBinary(): Promise<boolean> {
    try {
      const res = await backend.pickNpcBinary();
      return applyBinaryResult(res, "已切换 npc");
    } catch (err) {
      toast("error", "选择 npc 失败", errorMessage(err));
      return false;
    }
  }

  async function setNpcBinary(path: string): Promise<boolean> {
    try {
      const res = await backend.setNpcBinary(path);
      return applyBinaryResult(res, "已切换 npc");
    } catch (err) {
      toast("error", "设置 npc 失败", errorMessage(err));
      return false;
    }
  }

  async function downloadNpc(): Promise<boolean> {
    if (binaryDownloading.value) return false;
    binaryDownloading.value = true;
    binaryProgress.value = {
      stage: "准备下载",
      received: 0,
      total: 0,
      percent: 0,
    };
    try {
      const res = await backend.downloadNpc();
      return applyBinaryResult(res, "npc 下载完成");
    } catch (err) {
      toast("error", "下载 npc 失败", errorMessage(err));
      return false;
    } finally {
      binaryDownloading.value = false;
      binaryProgress.value = null;
    }
  }

  async function cancelNpcDownload(): Promise<void> {
    try {
      await backend.cancelNpcDownload();
    } finally {
      binaryDownloading.value = false;
    }
  }

  function setUpdateState(next: UpdateStateInfo): boolean {
    const incomingSeq = next.seq ?? 0;
    if (incomingSeq > 0 && incomingSeq < lastUpdateSeq) {
      return false;
    }
    if (incomingSeq > 0) {
      lastUpdateSeq = incomingSeq;
    }
    update.value = next;
    if (next.state === "downloading" && next.progress) {
      const progSeq = next.progress.seq ?? 0;
      if (progSeq === 0 || progSeq >= lastUpdateSeq) {
        if (progSeq > 0) lastUpdateSeq = progSeq;
        updateProgress.value = next.progress;
      }
    } else {
      updateProgress.value = null;
    }
    return true;
  }

  function setUpdateProgress(progress: UpdateProgress): void {
    if (update.value.state !== "downloading") {
      return;
    }
    const incomingSeq = progress.seq ?? 0;
    if (incomingSeq > 0 && incomingSeq < lastUpdateSeq) {
      return;
    }
    if (incomingSeq > 0) {
      lastUpdateSeq = incomingSeq;
    }
    updateProgress.value = progress;
    update.value = {
      ...update.value,
      seq: incomingSeq > 0 ? incomingSeq : update.value.seq,
      canceling: progress.stage === "正在取消" ? true : update.value.canceling,
      progress,
    };
  }

  async function checkUpdate(force = true): Promise<void> {
    try {
      const res = await backend.checkAppUpdate(force);
      const applied = setUpdateState(res.state);
      const shown = applied ? res.state : update.value;
      if (!res.result.ok) {
        toast("warn", "检查更新失败", res.result.message);
      } else if (shown.state === "downloading" || shown.state === "checking") {
        return;
      } else if (shown.state === "idle") {
        toast("success", "当前已是最新版本");
      } else if (force && shown.state === "available" && shown.latest) {
        toast("info", "发现新版本 v" + shown.latest.version);
      } else if (force && shown.state === "ready") {
        toast(
          "success",
          "新版本已就绪",
          "点击「重启并更新」立即生效",
        );
      }
    } catch (err) {
      toast("error", "检查更新失败", errorMessage(err));
    }
  }

  async function downloadUpdate(): Promise<void> {
    if (update.value.state === "downloading") return;
    try {
      const res = await backend.downloadAppUpdate();
      setUpdateState(res.state);
      if (!res.result.ok) {
        if (res.result.code === "canceled") {
          toast("info", "已取消下载更新");
        } else {
          toast("error", "下载更新失败", res.result.message);
        }
      } else if (res.state.state === "ready") {
        toast(
          "success",
          "更新包已下载并校验通过",
          "点击「重启并更新」立即生效",
        );
      }
    } catch (err) {
      toast("error", "下载更新失败", errorMessage(err));
    }
  }

  async function cancelUpdate(): Promise<void> {
    if (updateCanceling.value) return;
    try {
      const res = await backend.cancelAppUpdate();
      if (res && !res.ok) toast("warn", "取消更新失败", res.message);
    } catch (err) {
      toast("error", "取消更新失败", errorMessage(err));
    }
  }

  async function applyUpdate(
    stopAll: boolean,
    onNeedsStop?: () => void,
  ): Promise<boolean> {
    try {
      const res = await backend.applyAppUpdate(stopAll);
      if (res.ok) {
        toast("success", "正在重启并更新", res.message);
        return true;
      }
      if (!stopAll && onNeedsStop && res.code === "busy_profiles") {
        onNeedsStop();
        return false;
      }
      toast("error", "更新失败", res.message);
      return false;
    } catch (err) {
      toast("error", "更新失败", errorMessage(err));
      return false;
    }
  }

  async function discardUpdate(): Promise<void> {
    try {
      const res = await backend.discardAppUpdate();
      if (res && !res.ok) toast("warn", "放弃更新失败", res.message);
      await refreshUpdate();
    } catch (err) {
      toast("error", "放弃更新失败", errorMessage(err));
    }
  }

  async function refreshUpdate(): Promise<void> {
    try {
      setUpdateState(await backend.getUpdateState());
    } catch {
      /* ignore */
    }
  }

  function setCloseRequest(count: number | null): void {
    closeRequest.value = count;
  }

  async function confirmQuit(): Promise<void> {
    try {
      await backend.confirmQuit();
    } catch (err) {
      toast("error", "退出失败", errorMessage(err));
    }
  }

  async function openDataDir(): Promise<void> {
    try {
      const res = await backend.openDataDir();
      if (!res.ok) toast("error", "打开目录失败", res.message);
    } catch (err) {
      toast("error", "打开目录失败", errorMessage(err));
    }
  }

  async function openUpdateLog(): Promise<void> {
    try {
      const res = await backend.openUpdateLog();
      if (!res.ok) toast("warn", "更新日志", res.message);
    } catch (err) {
      toast("error", "打开更新日志失败", errorMessage(err));
    }
  }

  async function openReleasePage(): Promise<void> {
    try {
      const res = await backend.openReleasePage();
      if (!res.ok) toast("info", "开发构建", res.message);
    } catch (err) {
      toast("error", "打开发布页失败", errorMessage(err));
    }
  }

  async function openNpcReleasePage(): Promise<void> {
    try {
      const res = await backend.openNpcReleasePage();
      if (res && !res.ok) toast("error", "打开上游发布页失败", res.message);
    } catch (err) {
      toast("error", "打开上游发布页失败", errorMessage(err));
    }
  }

  async function openExternal(url: string): Promise<void> {
    try {
      const res = await backend.openExternal(url);
      if (res && !res.ok) toast("error", "打开链接失败", res.message);
    } catch (err) {
      toast("error", "打开链接失败", errorMessage(err));
    }
  }

  async function getDiagnostics(): Promise<string> {
    try {
      return await backend.getDiagnostics();
    } catch (err) {
      return errorMessage(err);
    }
  }

  return {
    bootstrapped,
    loading,
    fatal,
    appInfo,
    settings,
    settingsSaving,
    refreshing,
    binary,
    binaryCandidates,
    binaryProgress,
    binaryDownloading,
    update,
    updateProgress,
    warnings,
    toasts,
    closeRequest,
    lastRefreshedAt,
    setupSkipped,
    firstRun,
    theme,
    previewTheme,
    version,
    updateAvailable,
    updateReady,
    updateDownloading,
    updateCanceling,
    updateApplying,
    activeUpdateProgress,
    canDownloadUpdate,
    needsSetup,
    toast,
    pauseToast,
    resumeToast,
    dismissToast,
    clearToasts,
    load,
    refresh,
    patchSettings,
    saveSettings,
    detectNpcBinaries,
    pickNpcBinary,
    setNpcBinary,
    downloadNpc,
    cancelNpcDownload,
    setUpdateState,
    setUpdateProgress,
    checkUpdate,
    downloadUpdate,
    cancelUpdate,
    applyUpdate,
    discardUpdate,
    refreshUpdate,
    setCloseRequest,
    confirmQuit,
    openDataDir,
    openUpdateLog,
    openReleasePage,
    openNpcReleasePage,
    openExternal,
    getDiagnostics,
  };
});
