<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
definePageMeta({
  middleware: (to) =>
    navigateTo(
      { path: useLocalePath()('/settings'), query: { ...to.query, tab: 'tokens' } },
      { replace: true },
    ),
})
</script>
<template><div /></template>
