<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts" generic="T extends { id: string }">
// The wishes of a list in the chosen view. The list shows every wish whole. Tiles and lines open the
// same item in a dialog, and the open wish is in the address as `?wish=<id>`.
const props = defineProps<{ view: WishView; wishes: T[]; summary: (wish: T) => WishSummary }>()
defineSlots<{
  item: (scope: { wish: T; itemClass: string }) => unknown
  empty: () => unknown
}>()
const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const wishId = computed(() => (typeof route.query.wish === 'string' ? route.query.wish : null))
const openWish = computed(() =>
  props.view === 'list' ? undefined : props.wishes.find((wish) => wish.id === wishId.value),
)
// The last open wish stays in the dialog while it closes.
const lastWish = shallowRef<T>()
watch(
  openWish,
  (wish) => {
    if (wish) lastWish.value = wish
  },
  { immediate: true, flush: 'sync' },
)
const shownWish = computed(() => openWish.value ?? lastWish.value)

const buttonId = (id: string) => `open-wish-${id}`

function open(id: string) {
  // The mark stays with the entry of the history, also after a reload.
  void router.push({ query: { ...route.query, wish: id }, state: { openedWish: true } })
}

function removeFromAddress() {
  const query = { ...route.query }
  delete query.wish
  void router.replace({ query })
}

// Going back takes a moment. A second Escape in that time must not leave the page.
let closing = false
watch(wishId, () => {
  closing = false
})
function close() {
  if (closing) return
  closing = true
  if (window.history.state?.openedWish) router.back()
  else removeFromAddress()
}

// A wish that is not here, or not here any more after it was deleted or archived.
watch(
  [wishId, openWish, () => props.view],
  () => {
    if (props.view !== 'list' && wishId.value !== null && !openWish.value) removeFromAddress()
  },
  { immediate: true },
)

function returnFocus() {
  const button = lastWish.value && document.getElementById(buttonId(lastWish.value.id))
  ;(button ?? document.querySelector('h1'))?.focus()
}
</script>

<template>
  <slot v-if="wishes.length === 0" name="empty" />
  <ul v-else-if="view === 'list'" class="flex flex-col gap-3">
    <li v-for="wish in wishes" :key="wish.id">
      <slot name="item" :wish="wish" item-class="" />
    </li>
  </ul>
  <ul
    v-else-if="view === 'tiles'"
    class="grid grid-cols-2 gap-3 sm:grid-cols-[repeat(auto-fill,minmax(12rem,1fr))]"
  >
    <li v-for="wish in wishes" :key="wish.id" class="min-w-0">
      <WishTile :id="buttonId(wish.id)" :summary="summary(wish)" @open="open(wish.id)" />
    </li>
  </ul>
  <ul v-else class="divide-y overflow-hidden rounded-lg border bg-card">
    <li v-for="wish in wishes" :key="wish.id">
      <WishLine :id="buttonId(wish.id)" :summary="summary(wish)" @open="open(wish.id)" />
    </li>
  </ul>

  <!-- A press outside does not close it: the item can hold a comment that is half written. -->
  <UiDialog :open="openWish !== undefined" @update:open="(value: boolean) => value || close()">
    <CustomDialogContent
      :close-label="t('common.close')"
      :aria-describedby="undefined"
      class="max-h-[90dvh] overflow-y-auto bg-card p-0 pt-12 motion-reduce:transition-none sm:max-w-2xl"
      @interact-outside.prevent
      @close-auto-focus.prevent="returnFocus"
    >
      <UiDialogTitle class="sr-only">{{ t('wish.details') }}</UiDialogTitle>
      <!-- A key for each wish: a form that is open for one wish never shows for the next one. -->
      <div v-if="shownWish" :key="shownWish.id" class="min-w-0 wrap-anywhere">
        <slot name="item" :wish="shownWish" item-class="border-0 pt-0 shadow-none" />
      </div>
    </CustomDialogContent>
  </UiDialog>
</template>
