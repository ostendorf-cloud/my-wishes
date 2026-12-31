<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const links = useAccountLinks()
const route = useRoute()
const session = useSessionStore()
const localePath = useLocalePath()
const { t } = useI18n()
const current = computed(() => route.path.replace(/\/+$/, ''))
const title = computed(
  () => links.value.find((link) => link.to === current.value)?.label ?? t('accounts.account'),
)
useHead({ title })
const keys = computed(() => current.value.endsWith('/account/api-keys'))
const panel = ref<{ hasValue: boolean }>()
const endpoint = new URL('/api/mcp', location.origin).href
</script>
<template>
  <NuxtLayout name="default">
    <CustomPageFrame v-if="session.owner" :key="session.generation" kind="settings">
      <template #header>
        <h1 class="text-2xl font-semibold">{{ title }}</h1>
      </template>
      <template #aside>
        <nav class="flex flex-wrap gap-2 @3xl/page-frame:flex-col" :aria-label="t('settings.title')">
          <NuxtLink
            v-for="link in links"
            :key="link.to"
            :to="link.to"
            class="rounded-md px-3 py-2 hover:underline"
            exact-active-class="bg-muted font-semibold underline"
            >{{ link.label }}</NuxtLink
          >
        </nav>
      </template>
      <div class="grid min-w-0 gap-5">
        <!-- Keep an undisclosed one-time key available on browser Forward until dismissed. -->
        <CustomSettingsCard
          v-if="keys || panel?.hasValue"
          v-show="keys"
          id="api-tokens"
          :title="t('tokens.title')"
          :description="t('tokens.lead')"
        >
          <p class="break-all">
            {{ t('tokens.endpoint') }} <code>{{ endpoint }}</code>
          </p>
          <NuxtLink :to="localePath('/cli')" class="underline underline-offset-4">{{
            t('cli.title')
          }}</NuxtLink>
          <AccountPanel ref="panel" mode="tokens" :active="keys" />
        </CustomSettingsCard>
        <slot />
      </div>
    </CustomPageFrame>
  </NuxtLayout>
</template>
