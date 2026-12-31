<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { iconLinks } from '#shared/brand'

const { t, locale } = useI18n()

useHead({
  htmlAttrs: { lang: locale },
  titleTemplate: (title) => (title ? `${title} - ${t('app.name')}` : t('app.name')),
  link: iconLinks(useRuntimeConfig().app.baseURL),
})
</script>

<template>
  <NuxtRouteAnnouncer />
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>
