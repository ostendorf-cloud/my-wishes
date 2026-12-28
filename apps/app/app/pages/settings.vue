<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
const localePath = useLocalePath()
const session = useSessionStore()
useHead({ title: () => t('settings.title') })
</script>
<template>
  <section class="flex w-full max-w-lg flex-col gap-5">
    <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('settings.title') }}</h1>
    <p v-if="session.owner?.has_password">
      {{ t('settings.passwordHelp') }}
      <NuxtLink class="underline" :to="localePath('/tokens')">{{ t('settings.manageTokens') }}</NuxtLink>
    </p>
    <AccountPanel mode="settings" />
  </section>
</template>
