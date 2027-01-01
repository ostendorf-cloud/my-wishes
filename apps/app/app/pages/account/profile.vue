<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { settingsLabels } from '#ui/settings'
definePageMeta({ layout: 'account' })
const { locale, languages, choose } = useLanguageChoice()
const session = useSessionStore()
const { t } = useI18n()
</script>
<template>
  <div class="grid min-w-0 gap-5">
    <CustomSettingsCard id="account" :title="t('accounts.account')">
      <p v-if="!session.profile || accountName(session.profile)" class="break-all">
        {{ t('accounts.email') }} <span dir="auto">{{ session.owner?.email }}</span>
      </p>
      <AccountPanel mode="profile" />
    </CustomSettingsCard>
    <CustomSettingsAppearance
      id="appearance"
      :labels="settingsLabels[locale]"
      :locale="locale"
      :locales="languages"
      @update:locale="choose"
    />
  </div>
</template>
