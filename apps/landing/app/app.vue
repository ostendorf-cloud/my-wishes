<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { iconLinks } from '#shared/brand'

// The files of the site are named with the base path of the running site. The base path is a
// setting of the page and not of the bundle: static-server writes it into the HTML only.
useHead({
  link: iconLinks(useRuntimeConfig().app.baseURL),
})
</script>

<template>
  <NuxtRouteAnnouncer />
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>
