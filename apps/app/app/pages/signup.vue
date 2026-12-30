<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
definePageMeta({ layout: 'blank', middleware: 'signup-open' })
const { t } = useI18n()
useHead({ title: () => t('auth.signup.title') })
</script>
<template>
  <CustomPageFrame kind="reading">
    <section class="flex w-full flex-col gap-5">
      <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('auth.signup.title') }}</h1>
      <AccountPanel mode="signup" />
    </section>
  </CustomPageFrame>
</template>
