<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { takeMailLink } from '#ui/accounts'
definePageMeta({ layout: 'blank' })
const { t } = useI18n()
const localePath = useLocalePath()
useHead({ title: () => t('accounts.confirmEmail') })
const router = useRouter()
const link = shallowRef(await takeMailLink(router, 'confirmEmail'))
const revision = ref(0)
// Opening another link on the same page changes only the fragment.
watch(
  () => router.currentRoute.value.hash,
  async (hash) => {
    if (!hash || hash === '#main') return
    link.value = undefined
    revision.value++
    link.value = await takeMailLink(router, 'confirmEmail')
    revision.value++
  },
)
</script>
<template>
  <CustomPageFrame kind="reading">
    <section class="grid gap-4">
      <h1 class="text-2xl font-semibold">{{ t('accounts.confirmEmail') }}</h1>
      <AccountPanel v-if="link" :key="revision" mode="confirm" :link="link" />
      <p v-else>{{ t('accounts.invalidLink') }}</p>
      <NuxtLink class="underline" :to="localePath('/account/security')">{{
        t('accounts.security')
      }}</NuxtLink>
    </section>
  </CustomPageFrame>
</template>
