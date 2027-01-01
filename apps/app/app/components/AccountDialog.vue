<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import type { AccountLabels, AccountState } from '#ui/accounts'

// The form of a chosen account action, and the value that the server shows only once.
const props = withDefaults(
  defineProps<{
    state: AccountState
    labels: AccountLabels
    /** The new key or the recovery codes, once they may show. */
    value?: string
    open?: boolean
    /** Replaces the detail of the chosen action, which holds internal IDs. */
    detail?: string
    /** Gets the focus back after the dialog closed. */
    trigger?: HTMLElement
  }>(),
  { value: undefined, open: true, detail: undefined, trigger: undefined },
)
const shown = computed(() => props.open && !!(props.state.selected || props.value))
// A dialog lies above another one only when it joins the page later. An open panel can join after this
// component, so every opening starts a new dialog.
const opening = ref(0)
watch(shown, (now) => {
  if (now) opening.value++
})
// A value that is shown once stays when somebody clicks next to the dialog, for example on the message
// about the copy.
function keepValue(event: Event) {
  if (props.value && !props.state.selected) event.preventDefault()
}
</script>
<template>
  <UiDialog
    v-if="state.selected?.action !== 'deletion'"
    :key="opening"
    :open="shown"
    @update:open="!$event && state.dismiss()"
  >
    <CustomDialogContent
      class="max-h-[90dvh] overflow-y-auto"
      :close-label="labels.dismiss"
      @close-auto-focus.prevent="trigger?.focus()"
      @interact-outside="keepValue"
    >
      <TotpSetup v-if="state.selected && state.result.setup" :uri="state.result.setup" />
      <CustomAccountForm
        v-if="state.selected"
        :key="state.selected.action"
        :command="detail ? { ...state.selected, detail } : state.selected"
        :state="state"
        :labels="labels"
        @submit="state.submit"
      />
      <template v-else-if="value">
        <UiDialogTitle class="pe-8">{{ state.result.secret ? labels.secret : labels.codes }}</UiDialogTitle>
        <UiDialogDescription class="break-all whitespace-pre-wrap">{{ value }}</UiDialogDescription>
        <OneTimeValue :value="value" :kind="state.result.secret ? 'token' : 'codes'" />
        <UiDialogClose as-child
          ><UiButton variant="outline">{{ labels.dismiss }}</UiButton></UiDialogClose
        >
      </template>
    </CustomDialogContent>
  </UiDialog>
</template>
