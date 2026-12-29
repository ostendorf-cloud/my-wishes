<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { settingsLabels, settingsLink } from '#ui/settings'
const { t } = useI18n()
const route = useRoute()
const session = useSessionStore()
const { locale, languages, choose } = useLanguageChoice()
const labels = computed(() => settingsLabels[locale.value])
const groups = computed(() => [
  { id: 'general', label: labels.value.general, cards: ['account', 'appearance', 'security'] },
  { id: 'tokens', label: t('tokens.title'), cards: ['api-tokens', 'refused-calls'] },
  { id: 'data', label: labels.value.data, cards: ['delete'] },
])
const endpoint = new URL('/api/mcp', location.origin).href
useHead({ title: () => t('settings.title') })
</script>
<template>
  <CustomSettingsPage
    :labels="labels"
    :groups="groups"
    :card-labels="{
      security: t('accounts.security'),
      'api-tokens': t('tokens.title'),
      'refused-calls': t('tokens.refusedHeading'),
    }"
  >
    <template #account
      ><CustomSettingsAccount :labels="labels" display-name="" :email="session.owner?.email"
    /></template>
    <template #appearance
      ><CustomSettingsAppearance
        :labels="labels"
        :locale="locale"
        :locales="languages"
        @update:locale="choose"
    /></template>
    <template #security="{ active }">
      <CustomSettingsCard :title="t('accounts.security')">
        <p v-if="session.owner?.has_password">
          {{ t('settings.passwordHelp') }}
          <NuxtLink class="underline" :to="settingsLink(route, 'tokens')">{{
            t('settings.manageTokens')
          }}</NuxtLink>
        </p>
        <AccountPanel mode="settings" :active="active" /> </CustomSettingsCard
    ></template>
    <template #api-tokens="{ active }"
      ><CustomSettingsCard :title="t('tokens.title')" :description="t('tokens.lead')">
        <p class="break-all">
          {{ t('tokens.endpoint') }} <code>{{ endpoint }}</code>
        </p>
        <AccountPanel mode="tokens" :active="active" /></CustomSettingsCard
    ></template>
    <template #refused-calls="{ active }"
      ><CustomSettingsCard :title="t('tokens.refusedHeading')" :description="t('tokens.refusedText')"
        ><SettingsRefusedCalls :active="active" /></CustomSettingsCard
    ></template>
    <template #delete="{ active }"
      ><CustomSettingsDelete :labels="labels" :consequences="t('accounts.warning')"
        ><AccountPanel mode="data" :active="active" /></CustomSettingsDelete
    ></template>
  </CustomSettingsPage>
</template>
