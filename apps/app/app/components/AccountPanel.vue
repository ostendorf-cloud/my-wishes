<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { useAccounts, type MailLink, type ProviderReturn } from '#ui/accounts'

const props = withDefaults(
  defineProps<{
    active?: boolean
    link?: MailLink
    mode: 'confirm' | 'login' | 'signup' | 'data' | 'settings' | 'tokens' | 'return'
    handoff?: ProviderReturn
  }>(),
  { active: true, link: undefined, handoff: undefined },
)
const labels = useAccountLabels()
const { $accounts } = useNuxtApp()
const session = useSessionStore()
const route = useRoute()
const localePath = useLocalePath()
const { locales, locale, t } = useI18n()
const signIn = props.mode === 'login' || props.mode === 'signup'
const back =
  safeReturnPath(
    route.query.return_to,
    locales.value.map((l) => l.code),
  ) ?? localePath('/')
const config = signIn
  ? { ...$accounts, returnTo: back }
  : props.mode === 'tokens' || props.mode === 'data'
    ? { ...$accounts, returnTo: localePath(props.mode === 'tokens' ? '/tokens' : '/settings-data') }
    : $accounts
const actions = {
  confirmationMail: props.mode === 'confirm' || props.mode === 'data',
  apiKeys: props.mode === 'tokens' || props.mode === 'return',
  deletion: props.mode === 'data' || props.mode === 'return',
}
const state = useAccounts(
  config,
  () => labels.value,
  () => actions,
  props.link,
  props.handoff,
  () => locale.value,
)
const canVerify = computed(
  () =>
    session.owner?.email_confirmation_enabled &&
    state.snapshot?.deletion?.email_confirmation_required === false &&
    !state.snapshot.deletion.pending,
)
const commands = computed(() =>
  state.choices.filter(({ action }) => {
    if (props.mode === 'return' || action === 'logout') return false
    if (props.mode === 'confirm') return action === 'confirmEmail'
    if (props.mode === 'data') return action === 'sendMail' && canVerify.value
    if (props.mode === 'tokens') return action === 'create_api_key' || action === 'revoke'
    if (signIn) return action === props.mode || action === 'provider'
    if (action === 'link_oidc') return false
    if (action === 'change_password') return state.snapshot?.methods?.password_set
    if (action === 'setup_totp') return !state.snapshot?.methods?.totp_enabled
    return !!state.snapshot?.account
  }),
)
function connect(id: string) {
  const command = state.choices.find((c) => c.action === 'link_oidc' && c.target === id)
  if (command) state.choose(command)
}
const value = computed(() => state.result.secret ?? state.result.codes?.join('\n'))
watch(
  () => props.active,
  (active) => {
    if (!active && !value.value) state.dismiss()
    if (active && !state.selected && !value.value && !state.pending) void state.reload()
  },
)
watch(
  () => state.snapshot,
  async (snapshot) => {
    if (!snapshot || props.mode === 'confirm') return
    if (signIn && snapshot.account) {
      session.clear()
      await navigateTo(back)
      return
    }
    if (props.mode === 'return' && snapshot.account) {
      await session.load()
      return
    }
    if (snapshot.account && snapshot.methods) {
      session.set({
        ...snapshot.account,
        email_confirmation_enabled:
          session.owner?.id === snapshot.account.id ? session.owner.email_confirmation_enabled : undefined,
        has_password: snapshot.methods.password_set,
        totp_enabled: snapshot.methods.totp_enabled,
      })
    } else {
      session.clear()
      if (!signIn && props.mode !== 'return') await navigateTo(localePath('/login'))
    }
  },
)
// A value that is shown once stays when somebody clicks next to the dialog, for example on the message
// about the copy.
function keepValue(event: Event) {
  if (value.value && !state.selected) event.preventDefault()
}
const trigger = ref<HTMLElement>()
function rememberTrigger(event: MouseEvent) {
  if (event.target instanceof Element) trigger.value = event.target.closest('button') ?? undefined
}
</script>
<template>
  <section class="grid min-w-0 gap-4">
    <p role="status">{{ state.message }}</p>
    <UiButton v-if="!state.snapshot && !state.pending" @click="state.reload">{{ labels.retry }}</UiButton>
    <template v-if="state.snapshot">
      <p v-if="mode === 'settings' && state.snapshot.methods?.totp_enabled">
        {{ labels.remaining }} {{ state.snapshot.methods.recovery_codes_remaining }}
      </p>
      <p v-if="mode === 'tokens' && !state.snapshot.keys.length">{{ labels.emptyKeys }}</p>
      <CustomAccountDeletion
        v-if="mode === 'data' || (mode === 'return' && state.selected?.action === 'deletion')"
        :labels="labels"
        :locale="locale"
        :state="state"
        :consequences="labels.warning"
      />
      <p v-if="mode === 'data' && canVerify">{{ t('accounts.verifyHelp') }}</p>
      <UiButton
        v-if="mode === 'data' && !state.snapshot.deletion"
        :disabled="state.pending"
        @click="state.reload"
        >{{ labels.retry }}</UiButton
      >
      <div @click.capture="rememberTrigger">
        <CustomAccountActions
          :commands="commands"
          :labels="labels"
          :pending="state.pending"
          @choose="state.choose"
        />
        <CustomSignInButtons
          v-if="mode === 'settings' && state.snapshot.offered.providers.length"
          class="mt-3 max-w-sm"
          :providers="
            state.snapshot.offered.providers.map(({ id, display_name, kind }) => ({
              id,
              name: display_name,
              kind,
            }))
          "
          :label="labels.connectProvider"
          :disabled="state.pending"
          @choose="connect"
        />
      </div>
      <NuxtLink
        v-if="mode === 'login' && state.snapshot.offered.signup"
        class="underline"
        :to="{ path: localePath('/signup'), query: route.query }"
        >{{ labels.signup }}</NuxtLink
      >
      <NuxtLink
        v-if="mode === 'signup'"
        class="underline"
        :to="{ path: localePath('/login'), query: route.query }"
        >{{ labels.login }}</NuxtLink
      >
      <UiButton
        v-if="state.returning && !state.selected && !state.pending && !value"
        @click="state.dismiss"
        >{{ labels.dismiss }}</UiButton
      >
    </template>
    <UiDialog
      v-if="state.selected?.action !== 'deletion'"
      :open="active && !!(state.selected || value)"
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
          :command="state.selected"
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
  </section>
</template>
