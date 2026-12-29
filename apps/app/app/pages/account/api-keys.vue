<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
definePageMeta({ layout: 'account' })
const { t } = useI18n()
</script>
<template>
  <CustomSettingsCard
    id="refused-calls"
    :title="t('tokens.refusedHeading')"
    :description="t('tokens.refusedText')"
    ><SettingsRefusedCalls active
  /></CustomSettingsCard>
</template>
