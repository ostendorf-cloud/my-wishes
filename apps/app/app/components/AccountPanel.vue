<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { useAccounts, type MailLink, type ProviderReturn } from '#ui/accounts'

const props = withDefaults(
  defineProps<{
    active?: boolean
    link?: MailLink
    mode: 'confirm' | 'login' | 'signup' | 'profile' | 'security' | 'tokens' | 'return'
    handoff?: ProviderReturn
  }>(),
  { active: true, link: undefined, handoff: undefined },
)
const labels = useAccountLabels(props.mode === 'profile')

const { $accounts } = useNuxtApp()
const session = useSessionStore()
const generation = session.generation
const initialOwner = session.owner?.id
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
  ? { ...$accounts, returnTo: new URL(useRouter().resolve(back).href, location.origin).pathname }
  : props.mode === 'tokens' || props.mode === 'security'
    ? {
        ...$accounts,
        returnTo: useRouter().resolve(
          localePath(props.mode === 'tokens' ? '/account/api-keys' : '/account/security'),
        ).href,
      }
    : $accounts
const actions = {
  confirmationMail: props.mode === 'confirm' || props.mode === 'security',
  apiKeys: props.mode === 'tokens' || props.mode === 'return',
  deletion: props.mode === 'security' || props.mode === 'return',
}
const binding =
  props.mode === 'profile' || props.mode === 'tokens' || props.mode === 'security'
    ? useAccountSession(config)
    : undefined
const state = useAccounts(
  binding?.config ?? config,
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
    if (props.mode === 'profile' || action === 'deletion') return false
    if (action === 'sendMail') return canVerify.value
    if (props.mode === 'tokens') return action === 'create_api_key' || action === 'revoke'
    if (props.mode === 'signup') return action === 'signup' || action === 'provider'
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
const result = computed(() => state.result.secret ?? state.result.codes?.join('\n'))
const verified = ref(false)
const value = computed(() => (props.mode !== 'tokens' || verified.value ? result.value : undefined))
defineExpose({ hasValue: computed(() => !!result.value) })
watch(
  () => props.active,
  (active) => {
    if (!active && !result.value) state.dismiss()
    if (active && !state.selected && !result.value && !state.pending) void state.reload()
  },
)
if (props.mode === 'tokens' && binding) {
  watch([() => props.active, result], async ([active, secret], [wasActive], onCleanup) => {
    verified.value = false
    if (!active || !secret) return
    let stale = false
    onCleanup(() => {
      stale = true
    })
    // On Forward, keep the dialog closed until the server confirms the owner.
    const sameOwner = wasActive ? !!initialOwner : await binding.verifyOwner()
    if (stale) return
    if (!sameOwner || !binding.current()) {
      state.dismiss()
      location.reload()
      return
    }
    verified.value = true
  })
}
watch(
  () => state.snapshot,
  async (snapshot) => {
    // The callback clears the session before redemption. The destination guard loads it.
    if (!snapshot || props.mode === 'confirm' || props.mode === 'return') return
    if (signIn && !snapshot.account) return
    if (signIn && snapshot.account) {
      session.clear()
      await navigateTo(back)
      return
    }
    if (generation !== session.generation || session.owner?.id !== initialOwner) return
    if (snapshot.account && snapshot.methods && snapshot.account.id === initialOwner) {
      if (props.mode === 'profile') {
        if (!binding?.current()) return
        session.updateProfile(snapshot.account)
        return
      }
      session.owner = {
        ...snapshot.account,
        email_confirmation_enabled:
          session.owner?.id === snapshot.account.id ? session.owner.email_confirmation_enabled : undefined,
        has_password: snapshot.methods.password_set,
        totp_enabled: snapshot.methods.totp_enabled,
      }
    } else {
      session.clear()
      if (!signIn) await navigateTo(localePath('/login'))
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
  <CustomSignIn
    v-if="mode === 'login'"
    primary
    :state="state"
    :labels="labels"
    :divider="t('auth.login.divider')"
  />
  <section
    v-else-if="mode === 'return' && (state.loginReturn || (!state.selected && !value))"
    class="grid gap-4"
  >
    <CustomSignIn v-if="state.selected" primary :state="state" :labels="labels" />
    <template v-else>
      <p role="status">{{ state.message || (state.returning ? labels.pending : labels.canceled) }}</p>
      <NuxtLink v-if="!state.pending" class="underline" :to="localePath('/login')" replace>{{
        labels.login
      }}</NuxtLink>
    </template>
  </section>
  <section v-else class="grid min-w-0 gap-4">
    <p role="status">{{ state.message }}</p>
    <UiButton v-if="!state.snapshot && !state.pending" @click="state.reload">{{ labels.retry }}</UiButton>
    <template v-if="state.snapshot && generation === session.generation">
      <template
        v-if="mode === 'security' && state.snapshot.account?.id === initialOwner && state.snapshot.methods"
      >
        <CustomAccountProviders
          :identities="state.snapshot.methods.identities.items"
          :unknown-provider="labels.unknownProvider"
          :manage="t('sessions.manage')"
        />
        <CustomAccountSessions
          v-if="labels.sessions"
          :state="state"
          :labels="labels.sessions"
          :locale="locale"
        />
      </template>
      <p v-if="mode === 'security' && state.snapshot.methods?.totp_enabled">
        {{ labels.remaining }} {{ state.snapshot.methods.recovery_codes_remaining }}
      </p>
      <p v-if="mode === 'tokens' && !state.snapshot.keys.length">{{ labels.emptyKeys }}</p>
      <CustomProfileEditor
        v-if="
          mode === 'profile' &&
          labels.editor &&
          state.snapshot.account &&
          state.snapshot.account.id === session.owner?.id
        "
        :account="state.snapshot.account"
        :state="state"
        :labels="labels.editor"
        :cancel="labels.cancel"
      />
      <p v-if="mode === 'security' && state.snapshot.methods && !state.snapshot.methods.password_set">
        {{ t('accounts.providerPassword') }}
      </p>
      <p v-if="mode === 'security' && canVerify">{{ t('accounts.verifyHelp') }}</p>
      <UiButton
        v-if="mode === 'security' && !state.snapshot.deletion"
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
          v-if="mode === 'security' && state.snapshot.offered.providers.length"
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
      <CustomAccountDeletion
        v-if="mode === 'security' || (mode === 'return' && state.selected?.action === 'deletion')"
        id="delete"
        :labels="labels"
        :locale="locale"
        :state="state"
        :consequences="labels.warning"
      />
      <NuxtLink
        v-if="mode === 'signup'"
        class="underline"
        :to="{ path: localePath('/login'), query: route.query }"
        >{{ labels.login }}</NuxtLink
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
