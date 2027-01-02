<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The guest link of a list: create it, copy it, replace it, revoke it. The API answers no guest while the
// list is archived, so an archived list shows no link to copy. Its link can still be revoked.
const props = defineProps<{ list: Schemas['List'] }>()
const { t } = useI18n()
const notify = useNotify()
const { share, unshare } = useListMutations()
const changing = computed(() => share.isLoading.value || unshare.isLoading.value)
const replaceOpen = ref(false)
const revokeOpen = ref(false)

// The link has no locale: the page of the guest picks the language of the visitor.
const link = computed(() =>
  props.list.share_token && !props.list.archived
    ? `${location.origin}${useRuntimeConfig().app.baseURL}s/${props.list.share_token}`
    : null,
)

const description = computed(() => {
  if (!props.list.archived) return t('list.shareText')
  return props.list.share_token ? t('list.shareSuspended') : t('list.shareArchived')
})

async function create(rotated: boolean) {
  try {
    await share.mutateAsync(props.list.id)
    notify.success(rotated ? t('list.shareRotated') : t('list.shareCreated'))
  } catch (error) {
    notify.failure(error)
  }
}
async function revoke() {
  try {
    await unshare.mutateAsync(props.list.id)
    notify.success(t('list.shareRevoked'))
  } catch (error) {
    notify.failure(error)
  }
}
async function copy() {
  if (changing.value || !link.value) return
  try {
    await navigator.clipboard.writeText(link.value)
    notify.success(t('list.shareCopied'))
  } catch {
    notify.error(t('list.shareCopyFailed'))
  }
}
const inputId = useId()
</script>

<template>
  <UiCard>
    <UiCardHeader>
      <UiCardTitle class="text-lg">{{ t('list.shareHeading') }}</UiCardTitle>
      <UiCardDescription>{{ description }}</UiCardDescription>
    </UiCardHeader>
    <UiCardContent class="flex flex-col gap-3">
      <template v-if="list.share_token">
        <UiLabel v-if="link" :for="inputId">{{ t('list.shareLinkLabel') }}</UiLabel>
        <UiInput
          v-if="link"
          :id="inputId"
          :model-value="link"
          :disabled="changing"
          readonly
          class="font-mono text-sm"
          @focus="($event.target as HTMLInputElement).select()"
        />
        <div class="flex flex-wrap gap-2">
          <UiButton v-if="link" size="sm" class="min-h-11 md:min-h-8" :disabled="changing" @click="copy">{{
            t('list.shareCopy')
          }}</UiButton>
          <UiButton
            v-if="link"
            variant="outline"
            size="sm"
            class="min-h-11 md:min-h-8"
            :disabled="changing"
            @click="replaceOpen = true"
          >
            {{ t('list.shareNew') }}
          </UiButton>
          <UiButton
            variant="outline"
            size="sm"
            class="min-h-11 text-destructive md:min-h-8"
            :disabled="changing"
            @click="revokeOpen = true"
          >
            {{ t('list.shareRevoke') }}
          </UiButton>
        </div>
      </template>
      <div v-else-if="!list.archived">
        <UiButton class="min-h-11 md:min-h-9" :disabled="changing" @click="create(false)">
          {{ t('list.shareCreate') }}
        </UiButton>
      </div>
      <p class="text-sm text-muted-foreground">{{ t('list.blind') }}</p>
    </UiCardContent>
    <ConfirmDialog
      v-model:open="replaceOpen"
      :title="t('list.shareReplaceTitle')"
      :description="t('list.shareReplaceText')"
      :confirm-label="t('list.shareReplaceConfirm')"
      :cancel-label="t('common.cancel')"
      @confirm="create(true)"
    />
    <ConfirmDialog
      v-model:open="revokeOpen"
      :title="t('list.shareRevokeTitle')"
      :description="t('list.shareRevokeText')"
      :confirm-label="t('list.shareRevoke')"
      :cancel-label="t('common.cancel')"
      @confirm="revoke"
    />
  </UiCard>
</template>
