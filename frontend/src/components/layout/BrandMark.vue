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
          id="bm-teal"
          x1="0"
          y1="12"
          x2="0"
          y2="36"
          gradientUnits="userSpaceOnUse"
        >
          <stop offset="0" stop-color="#a5ffed" />
          <stop offset="0.5" stop-color="#5be7c8" />
          <stop offset="1" stop-color="#25bfa0" />
        </linearGradient>
        <linearGradient
          id="bm-indigo"
          x1="0"
          y1="12"
          x2="0"
          y2="36"
          gradientUnits="userSpaceOnUse"
        >
          <stop offset="0" stop-color="#b8c4ff" />
          <stop offset="0.5" stop-color="#8fa3ff" />
          <stop offset="1" stop-color="#6179ef" />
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

      <g stroke-linecap="round">
        <path d="M14.6 34.6V13.8" stroke="url(#bm-teal)" stroke-width="5.2" />
        <path d="M33.4 34.6V13.8" stroke="url(#bm-indigo)" stroke-width="5.2" />
      </g>
      <path
        d="M17.4 17.3 30.6 30.4"
        stroke="#bffcf1"
        stroke-opacity="0.52"
        stroke-width="1.4"
        stroke-linecap="round"
      />

      <circle
        cx="19.7"
        cy="20.2"
        r="2.35"
        fill="#0b171d"
        stroke="#5be7c8"
        stroke-width="1.1"
      />
      <circle cx="19.7" cy="20.2" r="0.72" fill="#a5ffed" />
      <circle
        cx="24"
        cy="24.7"
        r="3.15"
        fill="#0b171d"
        stroke="#d8fff8"
        stroke-width="1.3"
      />
      <circle cx="24" cy="24.7" r="0.95" fill="#ffffff" />
      <circle
        cx="28.3"
        cy="29.2"
        r="2.35"
        fill="#0b171d"
        stroke="#8fa3ff"
        stroke-width="1.1"
      />
      <circle cx="28.3" cy="29.2" r="0.72" fill="#dfe5ff" />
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
