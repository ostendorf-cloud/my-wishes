<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { takeProviderReturn, type ProviderReturn } from '#ui/accounts'
definePageMeta({ i18n: false, layout: 'blank' })
const { $accounts } = useNuxtApp()
const session = useSessionStore()
session.clear()
const router = useRouter()
const handoff = shallowRef<ProviderReturn>()
const waiting = ref(true)
onMounted(async () => {
  handoff.value = await takeProviderReturn(router, $accounts)
  waiting.value = false
})
const { t } = useI18n()
const localePath = useLocalePath()
useHead({ title: () => t('accounts.verify') })
</script>
<template>
  <CustomPageFrame kind="reading">
    <section class="grid min-w-0 gap-4">
      <p v-if="waiting" role="status">{{ t('accounts.pending') }}</p>
      <AccountPanel v-else-if="handoff" mode="return" :handoff="handoff" />
      <NuxtLink v-else :to="localePath('/login')">{{ t('accounts.login') }}</NuxtLink>
    </section>
  </CustomPageFrame>
</template>
