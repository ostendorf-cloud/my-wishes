<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { MessageSquareWarning, Plus } from '@lucide/vue'
import { ApiError } from '@my-wishes/api-client'

const { t, locale } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const notify = useNotify()

const id = computed(() => String(route.params.id))
// Data stays on the page when a later refresh fails, so an open answer keeps what was typed.
const { data, status, error, refetch } = useList(() => id.value)
// The refresh after a deletion here fails too, just before the page is left.
const removing = ref(false)
const gone = computed(
  () => !removing.value && error.value instanceof ApiError && error.value.code === 'not_found',
)
useHead({ title: () => data.value?.list.title ?? t('nav.lists') })

const {
  data: comments,
  status: commentsStatus,
  isLoading: commentsLoading,
  refetch: refetchComments,
} = useListComments(() => id.value)
const commentsByWish = computed(() => {
  const byWish = new Map<string, Schemas['Comment'][]>()
  for (const comment of comments.value?.items ?? []) {
    byWish.set(comment.wish_id, [...(byWish.get(comment.wish_id) ?? []), comment])
  }
  return byWish
})

const lists = useListMutations()
const includeLink = ref(false)
const pdfError = ref<string>()
const exporting = lists.exportPdf.isLoading
// The link of an archived list opens nothing, so a code for it would be useless on paper.
const canIncludeLink = computed(() => Boolean(data.value?.list.share_token && !data.value.list.archived))
watch(
  [id, () => data.value?.list.share_token, canIncludeLink],
  () => {
    includeLink.value = false
    pdfError.value = undefined
  },
  { flush: 'sync' },
)

async function downloadPdf() {
  const list = data.value?.list
  if (!list || exporting.value) return
  const include = canIncludeLink.value && includeLink.value
  includeLink.value = false
  pdfError.value = undefined
  try {
    const blob = await lists.exportPdf.mutateAsync({ id: list.id, locale: locale.value, include })
    if (list.id !== id.value || (include && list.share_token !== data.value?.list.share_token)) return
    const url = URL.createObjectURL(blob)
    try {
      const link = document.createElement('a')
      link.href = url
      link.download = 'wish-list.pdf'
      link.click()
    } finally {
      setTimeout(() => URL.revokeObjectURL(url), 1000)
    }
  } catch (error) {
    if (list.id !== id.value || (include && list.share_token !== data.value?.list.share_token)) return
    const failure = describeFailure(error)
    pdfError.value = failure.fields.pdf_text ? 'list.pdfTextError' : failure.messageKey
  }
}

const wishes = useWishMutations()
const commentMutations = useCommentMutations()
const view = useWishView()
const { ownerSummary } = useWishSummary()
const showArchived = ref(false)
const deleteOpen = ref(false)

const visible = computed(() =>
  (data.value?.wishes ?? []).filter((wish) => showArchived.value || !wish.archived),
)
const hasArchived = computed(() => (data.value?.wishes ?? []).some((wish) => wish.archived))

async function setListArchived(archived: boolean) {
  try {
    await lists.update.mutateAsync({ id: id.value, body: { archived } })
    notify.success(archived ? t('list.archived') : t('list.unarchived'))
  } catch (e) {
    notify.failure(e)
  }
}
async function removeList() {
  removing.value = true
  try {
    await lists.remove.mutateAsync(id.value)
    notify.success(t('list.deleted'))
    await navigateTo(localePath('/'))
  } catch (e) {
    removing.value = false
    notify.failure(e)
  }
}
async function setWishArchived(wishId: string, archived: boolean) {
  try {
    await wishes.update.mutateAsync({ id: wishId, body: { archived } })
    notify.success(archived ? t('wish.archived') : t('wish.unarchived'))
  } catch (e) {
    notify.failure(e)
  }
}
async function removeWish(wishId: string) {
  try {
    await wishes.remove.mutateAsync(wishId)
    notify.success(t('wish.deleted'))
  } catch (e) {
    notify.failure(e)
  }
}
async function answer(commentId: string, body: string): Promise<boolean> {
  try {
    await commentMutations.answerComment.mutateAsync({ commentId, body })
    notify.success(t('comments.answeredToast'))
    return true
  } catch (e) {
    notify.failure(e)
    return false
  }
}
async function removeComment(commentId: string) {
  try {
    await commentMutations.deleteComment.mutateAsync(commentId)
    notify.success(t('comments.deletedToast'))
  } catch (e) {
    notify.failure(e)
  }
}
</script>

<template>
  <CustomPageFrame v-if="!data || gone" kind="full">
    <PageState :status="status" :error="error" @retry="refetch()" />
  </CustomPageFrame>
  <CustomPageFrame v-else kind="split">
    <template #header>
      <div class="flex min-w-0 flex-col gap-2">
        <h1 tabindex="-1" class="text-2xl font-semibold wrap-anywhere outline-none">
          {{ data.list.title }}
        </h1>
        <p v-if="data.list.occasion || data.list.event_date" class="text-muted-foreground">
          {{
            [data.list.occasion, data.list.event_date ? formatDate(data.list.event_date, locale) : '']
              .filter(Boolean)
              .join(' · ')
          }}
        </p>
        <p v-if="data.list.greeting" class="whitespace-pre-line">{{ data.list.greeting }}</p>
        <div class="flex flex-wrap items-center gap-2">
          <UiBadge v-if="data.list.archived" variant="outline">{{ t('list.archivedBadge') }}</UiBadge>
          <span v-if="!data.list.reserve_open" class="text-sm text-muted-foreground">{{
            t('list.guestsClosed')
          }}</span>
        </div>
        <div class="flex flex-wrap gap-2">
          <UiButton as-child variant="outline" size="sm" class="min-h-11 md:min-h-8">
            <NuxtLink :to="localePath(`/lists/${data.list.id}/edit`)">{{ t('list.editList') }}</NuxtLink>
          </UiButton>
          <UiButton
            variant="outline"
            size="sm"
            class="min-h-11 md:min-h-8"
            @click="setListArchived(!data.list.archived)"
          >
            {{ data.list.archived ? t('list.unarchiveList') : t('list.archiveList') }}
          </UiButton>
          <UiButton
            variant="outline"
            size="sm"
            class="min-h-11 text-destructive md:min-h-8"
            @click="deleteOpen = true"
          >
            {{ t('list.deleteList') }}
          </UiButton>
        </div>
      </div>
    </template>
    <template #aside>
      <div class="flex flex-col gap-6">
        <SharePanel :list="data.list" />
        <div class="flex flex-col gap-4">
          <div v-if="canIncludeLink" class="flex flex-1 items-start gap-2">
            <UiCheckbox id="pdf-link" v-model="includeLink" :disabled="exporting" />
            <UiLabel for="pdf-link" class="flex-col items-start gap-1 leading-snug">
              {{ t('list.pdfLink') }}
              <span class="text-muted-foreground">{{ t('list.pdfWarning') }}</span>
            </UiLabel>
          </div>
          <UiAlert v-if="pdfError" variant="destructive" role="alert">
            <UiAlertDescription>{{ t(pdfError) }}</UiAlertDescription>
          </UiAlert>
          <UiButton variant="outline" class="min-h-11" :disabled="exporting" @click="downloadPdf">
            {{ exporting ? t('list.pdfPending') : t('list.pdfExport') }}
          </UiButton>
        </div>
      </div>
    </template>
    <div class="flex flex-col gap-6" data-layout-frame="content">
      <CommentsLoadError
        v-if="commentsStatus === 'error'"
        :loading="commentsLoading"
        @retry="refetchComments()"
      />
      <UiAlert v-else-if="comments?.truncated" role="status">
        <MessageSquareWarning aria-hidden="true" />
        <UiAlertDescription>{{ t('comments.truncated') }}</UiAlertDescription>
      </UiAlert>

      <div class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h2 class="text-xl font-semibold">{{ t('list.wishesHeading') }}</h2>
          <UiButton as-child class="min-h-11 md:min-h-9">
            <NuxtLink :to="localePath(`/lists/${data.list.id}/wishes/new`)"
              ><Plus aria-hidden="true" />{{ t('list.addWish') }}</NuxtLink
            >
          </UiButton>
        </div>
        <div v-if="hasArchived || visible.length > 0" class="flex flex-wrap items-center gap-3">
          <div v-if="hasArchived" class="flex items-center gap-2">
            <UiCheckbox id="show-archived-wishes" v-model="showArchived" />
            <UiLabel for="show-archived-wishes">{{ t('list.showArchived') }}</UiLabel>
          </div>
          <WishViewSwitch v-if="visible.length > 0" v-model="view" class="ml-auto" />
        </div>
        <WishViews :view="view" :wishes="visible" :summary="ownerSummary">
          <template #empty>
            <div class="rounded-lg border border-dashed p-6">
              <h3 class="text-lg font-semibold">
                {{ hasArchived ? t('list.noActiveTitle') : t('list.emptyTitle') }}
              </h3>
              <p class="text-muted-foreground">
                {{ hasArchived ? t('list.noActiveText') : t('list.emptyText') }}
              </p>
            </div>
          </template>
          <template #item="{ wish, itemClass }">
            <WishItem
              :class="itemClass"
              :wish="wish"
              :busy="
                wishes.update.isLoading.value ||
                wishes.remove.isLoading.value ||
                commentMutations.answerComment.isLoading.value ||
                commentMutations.deleteComment.isLoading.value
              "
              :comments="comments ? (commentsByWish.get(wish.id) ?? []) : undefined"
              :show-empty-comments="commentsStatus === 'success'"
              :send-answer="answer"
              @remove-comment="removeComment"
              @archive="setWishArchived(wish.id, true)"
              @unarchive="setWishArchived(wish.id, false)"
              @remove="removeWish(wish.id)"
            >
              <CommentsLoadError
                v-if="view !== 'list' && commentsStatus === 'error'"
                :loading="commentsLoading"
                @retry="refetchComments()"
              />
            </WishItem>
          </template>
        </WishViews>
      </div>

      <ConfirmDialog
        v-model:open="deleteOpen"
        :title="t('list.deleteTitle')"
        :description="t('list.deleteText')"
        :confirm-label="t('common.delete')"
        :cancel-label="t('common.cancel')"
        @confirm="removeList"
      />
    </div>
  </CustomPageFrame>
</template>
