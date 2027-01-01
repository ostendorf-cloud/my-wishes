<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
definePageMeta({
  middleware: (to) => {
    const target = accountDestination(to, 'tokens')
    return navigateTo({ ...target, path: useLocalePath()(target.path) }, { replace: true })
  },
})
</script>
<template><div /></template>
