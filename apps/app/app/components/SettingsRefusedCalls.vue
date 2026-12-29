<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t, locale } = useI18n()
const props = defineProps<{ active: boolean }>()
watch(
  () => props.active,
  (active) => {
    if (active) void refusals.refetch()
  },
)
const refusals = useMcpRefusals()
const reasonKeys: Record<string, string> = {
  scope: messageKey('tokens.reason.scope'),
  not_found: messageKey('tokens.reason.not_found'),
  invalid_input: messageKey('tokens.reason.invalid_input'),
  limit: messageKey('tokens.reason.limit'),
}

const reasonText = (value: string) => t(reasonKeys[value] ?? messageKey('tokens.reason.unknown'))
</script>
<template>
  <PageState
    :status="refusals.status.value"
    :error="refusals.error.value"
    :empty="(refusals.data.value ?? []).length === 0"
    :empty-title="t('tokens.refusedEmptyTitle')"
    :empty-text="t('tokens.refusedEmptyText')"
    @retry="refusals.refetch()"
  >
    <ul class="flex flex-col gap-2">
      <li
        v-for="item in refusals.data.value"
        :key="item.id"
        class="flex flex-col gap-1 rounded-lg border bg-card p-3 text-sm"
      >
        <p>
          <span class="font-mono">{{ item.tool }}</span>
          {{ t('tokens.refusedWith', { name: item.token_name }) }}
        </p>
        <p class="text-muted-foreground">
          {{ reasonText(item.reason) }}
          ·
          {{ formatDateTime(item.created_at, locale) }}
        </p>
      </li>
    </ul>
  </PageState>
</template>
