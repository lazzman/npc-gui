<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    value?: number
    indeterminate?: boolean
    tone?: 'accent' | 'warn' | 'error' | 'info' | 'ok'
    height?: number
    label?: string
  }>(),
  { value: 0, indeterminate: false, tone: 'accent', height: 6, label: '进度' },
)

const width = computed(() => Math.max(0, Math.min(100, props.value || 0)))
</script>

<template>
  <div
    v-if="indeterminate"
    class="progress is-indeterminate"
    :class="['tone-' + tone]"
    :style="{ height: height + 'px' }"
    role="progressbar"
    aria-valuemin="0"
    aria-valuemax="100"
    :aria-label="label"
  >
    <span class="indeterminate-fill" />
  </div>
  <progress
    v-else
    class="progress"
    :class="['tone-' + tone]"
    :style="{ height: height + 'px' }"
    :value="width"
    max="100"
    :aria-label="label"
  />
</template>

<style scoped>
.progress {
  display: block;
  width: 100%;
  appearance: none;
  -webkit-appearance: none;
  border: 0 solid;
  border-radius: 999px;
  overflow: hidden;
  background: var(--surface-3);
  --progress-bar-fill: var(--accent-btn);
  --progress-bar-indeterminate-size: 34%;
  --progress-bar-indeterminate-duration: 1.35s;
}

.progress.tone-accent {
  --progress-bar-fill: var(--accent-btn);
}

.progress.tone-ok {
  --progress-bar-fill: var(--ok);
}

.progress.tone-warn {
  --progress-bar-fill: var(--warn);
}

.progress.tone-error {
  --progress-bar-fill: var(--error);
}

.progress.tone-info {
  --progress-bar-fill: var(--info);
}

.progress::-webkit-progress-bar {
  background: transparent;
}

.progress::-webkit-progress-value {
  background: var(--progress-bar-fill);
  border-radius: 999px;
  transition: inline-size 160ms var(--ease);
}

.progress::-moz-progress-bar {
  background: var(--progress-bar-fill);
  border-radius: 999px;
  transition: inline-size 160ms var(--ease);
}

.indeterminate-fill {
  display: block;
  height: 100%;
  width: var(--progress-bar-indeterminate-size);
  border-radius: 999px;
  background: var(--progress-bar-fill);
  animation: progress-bar-indeterminate
    var(--progress-bar-indeterminate-duration) infinite linear;
}

@media (prefers-reduced-motion: reduce) {
  .indeterminate-fill {
    animation: none;
    width: 100%;
    opacity: 0.65;
  }
}

@keyframes progress-bar-indeterminate {
  from {
    transform: translateX(-110%);
  }
  to {
    transform: translateX(330%);
  }
}
</style>
