<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
definePageMeta({
  middleware: (to) => {
    const query = { ...to.query }
    const path = useLocalePath()(accountDestination('data', to.hash))
    delete query.tab
    return navigateTo({ path, query, hash: to.hash }, { replace: true })
  },
})
</script>
<template><div /></template>
