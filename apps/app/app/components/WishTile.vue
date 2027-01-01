<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { Gift } from '@lucide/vue'

// A wish as a tile with a large picture. The button of the title covers the whole tile.
const props = defineProps<{ id: string; summary: WishSummary }>()
const emit = defineEmits<{ open: [] }>()
const { t } = useI18n()

const failed = ref(false)
watch(
  () => props.summary.pictureSrc,
  () => {
    failed.value = false
  },
)
</script>

<template>
  <UiCard
    class="relative h-full gap-0 overflow-hidden py-0 has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-ring"
  >
    <div class="flex aspect-square w-full items-center justify-center bg-muted">
      <img
        v-if="summary.pictureSrc && !failed"
        :src="summary.pictureSrc"
        :alt="t('wish.pictureAlt', { title: summary.title })"
        loading="lazy"
        decoding="async"
        class="size-full object-cover"
        @error="failed = true"
      />
      <Gift v-else class="size-12 text-muted-foreground" aria-hidden="true" />
    </div>
    <div class="flex flex-col gap-1.5 p-3">
      <h3 class="font-semibold">
        <button
          :id="id"
          type="button"
          class="w-full text-left outline-none after:absolute after:inset-0"
          @click="emit('open')"
        >
          <span class="line-clamp-2 break-words text-ellipsis">{{ summary.title }}</span>
        </button>
      </h3>
      <p v-if="summary.price" class="text-sm tabular-nums">{{ summary.price }}</p>
      <div v-if="summary.states.length > 0" class="flex flex-wrap gap-1">
        <UiBadge v-for="state in summary.states" :key="state" variant="secondary">{{ state }}</UiBadge>
      </div>
    </div>
  </UiCard>
</template>
