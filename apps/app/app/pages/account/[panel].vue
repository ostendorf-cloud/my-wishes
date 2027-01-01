<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The address of one panel, for old bookmarks and for the way back from a provider.
definePageMeta({
  middleware: (to) => {
    const target = accountDestination(to, String(to.params.panel))
    return navigateTo({ ...target, path: useLocalePath()(target.path) }, { replace: true })
  },
})
</script>
<template><div /></template>
