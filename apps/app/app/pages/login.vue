<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
definePageMeta({ layout: 'blank' })
const { t } = useI18n()
useHead({ title: () => t('accounts.login') })
</script>
<template>
  <CustomPageFrame kind="full">
    <AccountPanel mode="login" />
  </CustomPageFrame>
</template>
