<script setup lang="ts">
// 水位即健康监测的占比；纯装饰，数值由旁边的文字给出。
withDefaults(defineProps<{ level?: number }>(), { level: 60 })
const wave = 'M0 14' + 'q150 -14 300 0t300 0'.repeat(4) + 'V28H0Z'
</script>
<template>
  <div class="tide" :style="{ height: Math.min(100, Math.max(0, level)) + '%' }" aria-hidden="true">
    <svg class="back" viewBox="0 0 2400 28" preserveAspectRatio="none"><path :d="wave" /></svg>
    <svg class="front" viewBox="0 0 2400 28" preserveAspectRatio="none"><path :d="wave" /></svg>
    <div class="body" />
  </div>
</template>
<style scoped>
.tide {
  position: absolute;
  inset: auto 0 0;
  overflow: hidden;
  transition: height 0.9s ease-out;
}
svg {
  position: absolute;
  top: 0;
  left: 0;
  width: 200%;
  min-width: 2400px;
  height: 28px;
  animation: drift 26s linear infinite;
}
.back {
  fill: var(--tide-back);
  animation-duration: 38s;
  animation-direction: reverse;
}
.front {
  top: 9px;
  fill: var(--tide-front);
}
.body {
  position: absolute;
  inset: 36px 0 0;
  background: var(--tide-front);
}
@keyframes drift {
  to {
    transform: translateX(-50%);
  }
}
@media (prefers-reduced-motion: reduce) {
  svg {
    animation: none;
  }
  .tide {
    transition: none;
  }
}
</style>
