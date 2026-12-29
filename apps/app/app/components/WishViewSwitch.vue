<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { AlignJustify, LayoutGrid, List } from '@lucide/vue'

// The switch between the views of the wishes. One view is always selected.
const view = defineModel<WishView>({ required: true })
const { t } = useI18n()

const choices = computed(() => [
  { value: 'list', icon: List, label: t('wish.view.list') },
  { value: 'tiles', icon: LayoutGrid, label: t('wish.view.tiles') },
  { value: 'compact', icon: AlignJustify, label: t('wish.view.compact') },
])

// The group sends an empty value when a person presses the selected button. The view stays then.
function choose(value: unknown) {
  if (value) view.value = parseWishView(value)
}
</script>

<template>
  <UiToggleGroup
    type="single"
    variant="outline"
    :aria-label="t('wish.view.label')"
    :model-value="view"
    @update:model-value="choose"
  >
    <UiToggleGroupItem
      v-for="choice in choices"
      :key="choice.value"
      :value="choice.value"
      :aria-label="choice.label"
      :title="choice.label"
      class="min-h-11 min-w-11 data-[state=on]:bg-primary data-[state=on]:text-primary-foreground data-[state=on]:hover:bg-primary data-[state=on]:hover:text-primary-foreground md:min-h-9 md:min-w-9"
    >
      <component :is="choice.icon" aria-hidden="true" />
    </UiToggleGroupItem>
  </UiToggleGroup>
</template>
