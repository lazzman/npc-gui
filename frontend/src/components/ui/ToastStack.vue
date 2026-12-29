<script setup lang="ts">
import { computed } from "vue";
import { CheckCircle2, Info, TriangleAlert, X, XCircle } from "lucide-vue-next";
import { useAppStore } from "@/stores/app";

const app = useAppStore();
const visibleToasts = computed(() => app.toasts.slice(-4));

const icons = {
  success: CheckCircle2,
  info: Info,
  warn: TriangleAlert,
  error: XCircle,
};
</script>

<template>
  <div class="toast-stack">
    <button
      v-if="app.toasts.length >= 3"
      class="toast-clear"
      type="button"
      @click="app.clearToasts"
    >
      清空全部提示（{{ app.toasts.length }}）
    </button>
    <TransitionGroup name="toast">
      <div
        v-for="toast in visibleToasts"
        :key="toast.id"
        class="toast"
        :class="'toast-' + toast.level"
        :role="toast.level === 'error' ? 'alert' : 'status'"
        :aria-live="toast.level === 'error' ? 'assertive' : 'polite'"
        aria-atomic="true"
        @mouseenter="app.pauseToast(toast.id)"
        @mouseleave="app.resumeToast(toast.id)"
        @focusin="app.pauseToast(toast.id)"
        @focusout="app.resumeToast(toast.id)"
      >
        <span class="toast-icon">
          <component :is="icons[toast.level]" :size="17" :stroke-width="1.9" />
        </span>
        <div class="toast-copy">
          <strong>{{ toast.message }}</strong>
          <p v-if="toast.detail">{{ toast.detail }}</p>
        </div>
        <button
          class="toast-close"
          type="button"
          aria-label="关闭提示"
          @click="app.dismissToast(toast.id)"
        >
          <X :size="14" />
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>

<style scoped>
.toast-stack {
  position: fixed;
  right: 20px;
  bottom: 20px;
  z-index: 120;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 9px;
  width: min(390px, calc(100vw - 40px));
  pointer-events: none;
}

.toast-clear {
  pointer-events: auto;
  min-height: 28px;
  padding: 0 10px;
  border: 1.5px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: var(--surface);
  color: var(--text-2);
  font-size: 12px;
  font-weight: 700;
  box-shadow: var(--shadow-sm);
}

.toast-clear:hover {
  background: var(--surface-2);
  color: var(--text);
}

.toast {
  width: 100%;
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 11px 12px;
  border: 1.5px solid var(--border-strong);
  border-radius: var(--radius-md);
  background: var(--surface);
  box-shadow: var(--shadow-lg);
  pointer-events: auto;
}

[data-theme="light"] .toast {
  background: var(--surface);
}

.toast-icon {
  display: grid;
  place-items: center;
  width: 26px;
  height: 26px;
  border-radius: var(--radius-sm);
  flex: none;
  margin-top: 1px;
}

.toast-success .toast-icon {
  color: var(--ok);
  background: var(--ok-soft);
}

.toast-info .toast-icon {
  color: var(--info);
  background: var(--info-soft);
}

.toast-warn .toast-icon {
  color: var(--warn);
  background: var(--warn-soft);
}

.toast-error .toast-icon {
  color: var(--error);
  background: var(--error-soft);
}

.toast-copy {
  flex: 1;
  min-width: 0;
  padding-top: 2px;
}

.toast-copy strong {
  display: block;
  font-size: 12.5px;
  font-weight: 600;
  line-height: 1.35;
}

.toast-copy p {
  margin-top: 2px;
  color: var(--text-3);
  font-size: 12px;
  line-height: 1.45;
  word-break: break-word;
}

.toast-close {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  flex: none;
  border: 0;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-3);
}

@media (max-width: 560px) {
  .toast-stack {
    bottom: 72px;
    right: 12px;
    width: calc(100vw - 24px);
  }
}

.toast-close:hover {
  color: var(--text);
  background: var(--surface-hover);
}

.toast-enter-active,
.toast-leave-active {
  transition:
    opacity 180ms var(--ease),
    transform 180ms var(--ease);
}

.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateX(14px);
}
</style>
