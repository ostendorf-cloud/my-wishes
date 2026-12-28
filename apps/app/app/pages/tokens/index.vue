<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t, locale } = useI18n()
useHead({ title: () => t('tokens.title') })
const endpoint = new URL('/api/mcp', location.origin).href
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
  <section class="flex flex-col gap-8">
    <div>
      <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('tokens.title') }}</h1>
      <p class="text-muted-foreground">{{ t('tokens.lead') }}</p>
    </div>

    <p class="break-all">
      {{ t('tokens.endpoint') }} <code>{{ endpoint }}</code>
    </p>
    <AccountPanel mode="tokens" />
    <section class="flex flex-col gap-3" aria-labelledby="tokens-refused">
      <div>
        <h2 id="tokens-refused" class="text-lg font-semibold">{{ t('tokens.refusedHeading') }}</h2>
        <p class="text-sm text-muted-foreground">{{ t('tokens.refusedText') }}</p>
      </div>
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
    </section>
  </section>
</template>
