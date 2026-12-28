<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// What an authenticator app needs during the setup: the QR code, the key to type and a link for the
// app on the same device. `uri` is the otpauth address of the server.
const props = defineProps<{ uri: string }>()
const { t } = useI18n()
// The key in blocks of four, so it is easy to type.
const key = computed(
  () =>
    new URL(props.uri).searchParams
      .get('secret')
      ?.match(/.{1,4}/g)
      ?.join(' ') ?? '',
)
// The form below focuses its code field, which scrolls a small dialog past the QR code. Scroll back to it.
const root = useTemplateRef('root')
onMounted(async () => {
  await nextTick()
  root.value?.scrollIntoView({ block: 'center' })
})
</script>

<template>
  <div ref="root" class="grid min-w-0 gap-3">
    <p class="pe-8">{{ t('accounts.scan') }}</p>
    <TotpQrCode :value="uri" :label="t('accounts.qrLabel')" />
    <div>
      <p class="text-sm text-muted-foreground">{{ t('accounts.setupKey') }}</p>
      <p class="font-mono text-sm break-words" data-testid="totp-key">{{ key }}</p>
    </div>
    <a :href="uri" class="underline">{{ t('accounts.openInApp') }}</a>
  </div>
</template>
