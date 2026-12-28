<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// Buttons for a value that the server shows only once: a new API token or the recovery codes.
const props = defineProps<{ value: string; kind: 'token' | 'codes' }>()
const { t } = useI18n()
const notify = useNotify()

async function copy() {
  try {
    await navigator.clipboard.writeText(props.value)
    notify.success(props.kind === 'token' ? t('accounts.tokenCopied') : t('accounts.codesCopied'))
  } catch {
    notify.error(t('accounts.copyFailed'))
  }
}
function download() {
  const url = URL.createObjectURL(new Blob([`${props.value}\n`], { type: 'text/plain' }))
  const link = document.createElement('a')
  link.href = url
  link.download = t('settings.totp.fileName')
  link.click()
  URL.revokeObjectURL(url)
}
</script>

<template>
  <div class="flex flex-wrap gap-3">
    <UiButton class="min-h-11 md:min-h-9" @click="copy">
      {{ kind === 'token' ? t('accounts.copyToken') : t('accounts.copyCodes') }}
    </UiButton>
    <UiButton v-if="kind === 'codes'" variant="outline" class="min-h-11 md:min-h-9" @click="download">
      {{ t('accounts.downloadCodes') }}
    </UiButton>
  </div>
</template>
