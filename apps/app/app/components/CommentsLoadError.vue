<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { MessageSquareWarning } from '@lucide/vue'

defineProps<{ loading: boolean }>()
const emit = defineEmits<{ retry: [] }>()
const { t } = useI18n()
</script>

<template>
  <UiAlert variant="destructive" role="alert">
    <MessageSquareWarning aria-hidden="true" />
    <UiAlertDescription>
      <p>{{ t('comments.loadFailed') }}</p>
      <UiButton
        class="mt-3 min-h-11 md:min-h-8"
        variant="secondary"
        size="sm"
        :disabled="loading"
        @click="emit('retry')"
      >
        {{ t('common.retry') }}
      </UiButton>
    </UiAlertDescription>
  </UiAlert>
</template>
