<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { KeyRound } from '@lucide/vue'
import type { AccountLabels, Command, Schema } from '#ui/accounts'

// The API keys of the owner, one row each. Only the button at the end of a row starts the deletion.
const props = defineProps<{
  keys: Schema['APIKey'][]
  commands: Command[]
  labels: AccountLabels
  pending: boolean
}>()
const emit = defineEmits<{ choose: [command: Command] }>()
const { t, locale } = useI18n()

const rights = computed<Record<string, string>>(() => ({
  read: t('account.keyRead'),
  write: t('account.keyWrite'),
  full: t('account.keyFull'),
}))
function lastUse(key: Schema['APIKey']) {
  const use = apiKeyUse(key.last_used_at, locale.value)
  if (use === 'never') return t('account.keyNeverUsed')
  if (use === 'today') return t('account.keyUsedToday')
  return use && t('account.keyUsedOn', { date: use.date })
}
const rows = computed(() =>
  props.keys.map((key) => ({
    id: key.id,
    name: key.name,
    tone: key.scope === 'read' ? ('blue' as const) : ('pink' as const),
    detail: [rights.value[key.scope] ?? key.scope, lastUse(key)].filter(Boolean).join(' · '),
    revoke: props.commands.find(({ action, target }) => action === 'revoke' && target === key.id),
  })),
)
const create = computed(() => props.commands.find(({ action }) => action === 'create_api_key'))

const createButton = useTemplateRef<{ $el: HTMLElement }>('createButton')
const chosen = ref<string>()
function choose(command: Command) {
  chosen.value = command.target
  emit('choose', command)
}
// A deleted key takes its button with it, so the focus goes to the button that is always there.
watch(
  () => !props.pending && !!chosen.value && !props.keys.some(({ id }) => id === chosen.value),
  (deleted) => {
    if (!deleted) return
    chosen.value = undefined
    createButton.value?.$el.focus()
  },
  { flush: 'post' },
)
</script>

<template>
  <ul v-if="rows.length" class="min-w-0 divide-y" :aria-label="labels.apiKeys">
    <!-- With large text the button moves below the name instead of squeezing it. -->
    <li v-for="row in rows" :key="row.id" class="flex flex-wrap items-center py-2.5">
      <div class="flex min-w-0 flex-1 basis-40 items-center gap-3">
        <CustomMark color-key="api-key" :tone="row.tone" soft class="size-9!"
          ><KeyRound class="size-4.5"
        /></CustomMark>
        <div class="min-w-0 wrap-anywhere">
          <p class="text-[0.9375rem]/5.5 font-semibold">{{ row.name }}</p>
          <p class="text-sm text-muted-foreground">{{ row.detail }}</p>
        </div>
      </div>
      <UiButton
        v-if="row.revoke"
        variant="ghost"
        class="-me-3 ms-auto min-h-11 px-3 text-destructive hover:text-destructive focus-visible:ring-ring"
        :aria-label="t('account.deleteKey', { name: row.name })"
        :disabled="pending"
        @click="choose(row.revoke)"
        >{{ labels.revoke }}</UiButton
      >
    </li>
  </ul>
  <UiButton
    v-if="create"
    ref="createButton"
    class="h-auto min-h-11 max-w-full justify-self-start whitespace-normal focus-visible:ring-ring md:min-h-9"
    :disabled="pending"
    @click="choose(create)"
    >{{ labels.create_api_key }}</UiButton
  >
</template>
