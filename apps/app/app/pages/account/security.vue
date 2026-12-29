<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
definePageMeta({ layout: 'account' })
const session = useSessionStore()
const localePath = useLocalePath()
const { t } = useI18n()
</script>
<template>
  <CustomSettingsCard id="security" :title="t('accounts.account')">
    <p v-if="session.owner?.has_password">
      {{ t('settings.passwordHelp') }}
      <NuxtLink class="underline" :to="localePath('/account/api-keys')">{{
        t('settings.manageTokens')
      }}</NuxtLink>
    </p>
    <AccountPanel mode="security" />
  </CustomSettingsCard>
</template>
