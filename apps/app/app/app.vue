<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { iconLinks, productName } from '#shared/brand'

const { locale } = useI18n()

useHead({
  htmlAttrs: { lang: locale },
  titleTemplate: (title) => (title ? `${title} - ${productName}` : productName),
  link: iconLinks(useRuntimeConfig().app.baseURL),
})
</script>

<template>
  <NuxtRouteAnnouncer />
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>
