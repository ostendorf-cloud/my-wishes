<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { ApiError } from '@my-wishes/api-client'

// The page of a guest, behind the secret token in the link. It needs no account.
definePageMeta({ layout: 'blank' })
const { t, locale } = useI18n()
const route = useRoute()
const notify = useNotify()

const token = computed(() => String(route.params.token))
// Data stays on the page when a later refresh fails, so an open form keeps what was typed.
const { data, status, error, refetch } = useSharedList(() => token.value)
useHead({ title: () => data.value?.title ?? t('guest.notFoundTitle') })

const view = useWishView()
const { guestSummary } = useWishSummary()

const gone = computed(() => error.value instanceof ApiError && error.value.code === 'not_found')
const { reserve, release, pledge, withdraw, comment, removeComment } = useGuestMutations(() => token.value)
const busy = computed(
  () =>
    reserve.isLoading.value ||
    release.isLoading.value ||
    pledge.isLoading.value ||
    withdraw.isLoading.value ||
    comment.isLoading.value ||
    removeComment.isLoading.value,
)
// Keep errors with the wish that was being edited.
const reserveFailure = ref<{ wishId: string; failure: Failure } | null>(null)
const pledgeFailure = ref<{ wishId: string; failure: Failure } | null>(null)
const commentFailure = ref<{ wishId: string; failure: Failure } | null>(null)

// A wish that left the list has no card any more, so its reason goes to the page.
function keepWithWish(wishId: string, error: unknown) {
  if (data.value?.wishes.some((wish) => wish.id === wishId))
    return { wishId, failure: describeFailure(error) }
  notify.failure(error)
  return null
}

async function take(wishId: string, quantity: number, name: string): Promise<boolean> {
  reserveFailure.value = null
  try {
    await reserve.mutateAsync({ wishId, quantity, name })
    notify.success(t('guest.reservedToast'))
    return true
  } catch (e) {
    reserveFailure.value = keepWithWish(wishId, e)
    return false
  }
}
async function giveBack(wishId: string) {
  try {
    await release.mutateAsync(wishId)
    notify.success(t('guest.releasedToast'))
  } catch (e) {
    notify.failure(e)
  }
}
async function sendComment(wishId: string, body: string, name: string): Promise<boolean> {
  commentFailure.value = null
  try {
    await comment.mutateAsync({ wishId, body, name })
    notify.success(t('guest.comments.sentToast'))
    return true
  } catch (e) {
    const failure = describeFailure(e)
    if (failure.code === 'validation_failed') commentFailure.value = { wishId, failure }
    else notify.failure(e)
    return false
  }
}
async function deleteComment(wishId: string, commentId: string) {
  try {
    await removeComment.mutateAsync({ wishId, commentId })
    notify.success(t('guest.comments.deletedToast'))
  } catch (e) {
    notify.failure(e)
  }
}
async function chipIn(wishId: string, amountCents: number, name: string) {
  pledgeFailure.value = null
  try {
    await pledge.mutateAsync({ wishId, amountCents, name })
    notify.success(t('guest.pledgeToast'))
    return true
  } catch (e) {
    pledgeFailure.value = keepWithWish(wishId, e)
    return false
  }
}
async function takeBack(wishId: string) {
  try {
    await withdraw.mutateAsync(wishId)
    notify.success(t('guest.withdrawnToast'))
  } catch (e) {
    notify.failure(e)
  }
}
</script>

<template>
  <CustomPageFrame kind="full">
    <section v-if="gone" class="flex flex-col gap-3">
      <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('guest.notFoundTitle') }}</h1>
      <p class="text-muted-foreground">{{ t('guest.notFound') }}</p>
    </section>
    <PageState v-else :status="data ? 'success' : status" :error="error" @retry="refetch()">
      <section v-if="data" class="flex flex-col gap-6">
        <div class="flex min-w-0 flex-col gap-2">
          <h1 tabindex="-1" class="text-2xl font-semibold wrap-anywhere outline-none">{{ data.title }}</h1>
          <p v-if="data.occasion || data.event_date" class="text-muted-foreground">
            {{
              [data.occasion, data.event_date ? formatDate(data.event_date, locale) : '']
                .filter(Boolean)
                .join(' · ')
            }}
          </p>
          <p v-if="data.greeting" class="whitespace-pre-line">{{ data.greeting }}</p>
          <UiAlert v-if="!data.reserve_open" role="status">
            <UiAlertDescription>{{ t('guest.closed') }}</UiAlertDescription>
          </UiAlert>
        </div>
        <div class="flex flex-col gap-3">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <h2 class="text-xl font-semibold">{{ t('guest.wishesHeading') }}</h2>
            <WishViewSwitch v-if="data.wishes.length > 0" v-model="view" />
          </div>
          <WishViews :view="view" :wishes="data.wishes" :summary="(wish) => guestSummary(wish, token)">
            <template #empty>
              <div class="rounded-lg border border-dashed p-6">
                <h3 class="text-lg font-semibold">{{ t('guest.emptyTitle') }}</h3>
                <p class="text-muted-foreground">{{ t('guest.emptyText') }}</p>
              </div>
            </template>
            <template #item="{ wish, itemClass }">
              <SharedWishItem
                :class="itemClass"
                :wish="wish"
                :token="token"
                :open="data.reserve_open"
                :busy="busy"
                :comment-failure="commentFailure?.wishId === wish.id ? commentFailure.failure : null"
                :send-comment="(body, name) => sendComment(wish.id, body, name)"
                :reserve-failure="reserveFailure?.wishId === wish.id ? reserveFailure.failure : null"
                :send-reservation="(quantity, name) => take(wish.id, quantity, name)"
                :pledge-failure="pledgeFailure?.wishId === wish.id ? pledgeFailure.failure : null"
                :send-pledge="(amountCents, name) => chipIn(wish.id, amountCents, name)"
                @release="giveBack(wish.id)"
                @remove-comment="(id) => deleteComment(wish.id, id)"
                @withdraw="takeBack(wish.id)"
              />
            </template>
          </WishViews>
        </div>
      </section>
    </PageState>
  </CustomPageFrame>
</template>
