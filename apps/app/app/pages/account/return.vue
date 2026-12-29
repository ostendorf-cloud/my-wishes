<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { takeProviderReturn } from '#ui/accounts'
definePageMeta({ i18n: false, layout: 'blank' })
const { $accounts } = useNuxtApp()
const session = useSessionStore()
session.clear()
const handoff = await takeProviderReturn(useRouter(), $accounts)
const { t } = useI18n()
const localePath = useLocalePath()
useHead({ title: () => t('accounts.verify') })
</script>
<template>
  <section class="grid min-w-0 gap-4">
    <h1 class="text-2xl font-semibold">{{ t('accounts.verify') }}</h1>
    <AccountPanel v-if="handoff" mode="return" :handoff="handoff" />
    <NuxtLink v-else :to="localePath('/login')">{{ t('accounts.login') }}</NuxtLink>
  </section>
</template>
