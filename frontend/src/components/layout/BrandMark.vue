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
      <defs>
        <linearGradient
          id="bm-vermilion"
          x1="11"
          y1="11"
          x2="11"
          y2="37"
          gradientUnits="userSpaceOnUse"
        >
          <stop offset="0" stop-color="#ea532a" />
          <stop offset="0.5" stop-color="#d23f19" />
          <stop offset="1" stop-color="#b83211" />
        </linearGradient>
        <linearGradient
          id="bm-chalk"
          x1="34"
          y1="11"
          x2="34"
          y2="37"
          gradientUnits="userSpaceOnUse"
        >
          <stop offset="0" stop-color="#ffffff" />
          <stop offset="1" stop-color="#ebe4d7" />
        </linearGradient>
      </defs>

      <rect x="1.5" y="1.5" width="45" height="45" rx="8" fill="#171614" />
      <rect
        x="1.5"
        y="1.5"
        width="45"
        height="45"
        rx="8"
        stroke="rgb(253 250 244 / 24%)"
        stroke-width="1.5"
      />

      <path
        d="M15.2 14.4 32.8 33.6"
        stroke="#f0b132"
        stroke-width="3.2"
        stroke-linecap="butt"
      />

      <rect
        x="10.5"
        y="11"
        width="6"
        height="26"
        rx="1.4"
        fill="url(#bm-vermilion)"
      />
      <rect
        x="31.5"
        y="11"
        width="6"
        height="26"
        rx="1.4"
        fill="url(#bm-chalk)"
      />

      <circle cx="24" cy="24" r="5.6" fill="#171614" />
      <circle
        cx="24"
        cy="24"
        r="4.1"
        fill="#171614"
        stroke="#f0b132"
        stroke-width="1.5"
      />
      <circle cx="24" cy="24" r="1.45" fill="#fdfaf4" />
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
