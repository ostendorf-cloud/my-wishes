<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
// The key starts a new page for another session, without drafts or an API key of the one before.
const session = useSessionStore()
useHead({ title: () => t('account.title') })
</script>
<template>
  <AccountSettings v-if="session.owner" :key="session.generation" />
</template>
