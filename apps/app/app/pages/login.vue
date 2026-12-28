<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
definePageMeta({ layout: 'blank' })
const { t } = useI18n()
useHead({ title: () => t('auth.login.title') })
</script>
<template>
  <section class="flex w-full max-w-lg flex-col gap-5">
    <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('auth.login.title') }}</h1>
    <AccountPanel mode="login" />
  </section>
</template>
