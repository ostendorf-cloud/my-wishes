<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// A wish as one line: the title, the price and the most important state. The button of the title
// covers the whole line.
defineProps<{ id: string; summary: WishSummary }>()
const emit = defineEmits<{ open: [] }>()
</script>

<template>
  <div
    class="relative flex min-h-11 items-center gap-3 px-3 py-2 hover:bg-muted has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-ring has-[:focus-visible]:ring-inset"
  >
    <h3 class="min-w-0 flex-1 font-medium">
      <button
        :id="id"
        type="button"
        class="block w-full text-left outline-none after:absolute after:inset-0"
        @click="emit('open')"
      >
        <span class="block truncate">{{ summary.title }}</span>
      </button>
    </h3>
    <span v-if="summary.price" class="shrink-0 text-sm tabular-nums">{{ summary.price }}</span>
    <UiBadge v-if="summary.states[0]" variant="secondary">{{ summary.states[0] }}</UiBadge>
  </div>
</template>
