<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The provider handoff keeps only the path. Restore the Data tab after fresh proof.
definePageMeta({
  middleware: () =>
    navigateTo({ path: useLocalePath()('/settings'), query: { tab: 'data' } }, { replace: true }),
})
</script>
<template><div /></template>
