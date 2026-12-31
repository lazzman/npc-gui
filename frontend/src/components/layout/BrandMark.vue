<script setup lang="ts">
withDefaults(
  defineProps<{
    size?: number;
  }>(),
  { size: 34 },
);
</script>

<template>
  <span class="brand-mark" :style="{ width: size + 'px', height: size + 'px' }">
    <svg viewBox="0 0 48 48" fill="none" aria-hidden="true">
      <rect x="1.5" y="1.5" width="45" height="45" rx="8" fill="#212127" />
      <rect
        x="1.5"
        y="1.5"
        width="45"
        height="45"
        rx="8"
        stroke="rgb(141 143 160 / 58%)"
        stroke-width="1.5"
      />

      <path
        d="M15.1 13.5 32.9 34"
        stroke="#77798a"
        stroke-width="3.5"
        stroke-linecap="butt"
      />

      <rect
        x="11"
        y="9.5"
        width="6"
        height="26.5"
        rx="1.4"
        fill="#d5d6e4"
      />
      <rect
        x="31"
        y="9.5"
        width="6"
        height="26.5"
        rx="1.4"
        fill="#f3f3f5"
      />

      <circle cx="24" cy="22.5" r="6.8" fill="#414250" />
      <circle
        cx="24"
        cy="22.5"
        r="4.5"
        fill="#212127"
        stroke="#d5d6e4"
        stroke-width="1.5"
      />
      <circle cx="24" cy="22.5" r="1.4" fill="#f3f3f5" />
    </svg>
  </span>
</template>

<style scoped>
.brand-mark {
  display: inline-flex;
  flex: none;
  border-radius: 8px;
}

.brand-mark svg {
  width: 100%;
  height: 100%;
  display: block;
}
</style>
