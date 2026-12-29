<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
const { locale, languages, languageLabel, choose } = useLanguageChoice()
</script>

<template>
  <CustomHeaderControls
    :model-value="locale"
    :locales="languages"
    :language-label="languageLabel"
    :theme-label="t('preferences.theme')"
    :light-label="t('theme.light')"
    :dark-label="t('theme.dark')"
    :system-label="t('theme.system')"
    @update:model-value="choose"
  />
</template>
