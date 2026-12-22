<script setup lang="ts">
defineProps<{ source: string }>();
</script>
<template>
  <span class="source" :class="{ alt: source === 'B' }">{{ source }}</span>
</template>
