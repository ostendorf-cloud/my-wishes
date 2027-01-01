<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { useAccounts, type MailLink, type ProviderReturn } from '#ui/accounts'
import { productName } from '#shared/brand'

// The account flows on a page of their own: sign-in, sign-up, the link of an email and the way back from
// a provider. The signed-in controls are in AccountSettings.
const props = withDefaults(
  defineProps<{
    link?: MailLink
    mode: 'confirm' | 'login' | 'signup' | 'return'
    handoff?: ProviderReturn
  }>(),
  { link: undefined, handoff: undefined },
)
const labels = useAccountLabels()

const { $accounts } = useNuxtApp()
const session = useSessionStore()
const generation = session.generation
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
  ? { ...$accounts, returnTo: providerReturnPath(useRouter().resolve(back).href) }
  : $accounts
const actions = {
  confirmationMail: props.mode === 'confirm',
  apiKeys: props.mode === 'return',
  deletion: props.mode === 'return',
}
const state = useAccounts(
  config,
  () => labels.value,
  () => actions,
  props.link,
  props.handoff,
  () => locale.value,
)
const commands = computed(() =>
  state.choices.filter(({ action }) => {
    if (props.mode === 'return') return false
    if (props.mode === 'confirm') return action === 'confirmEmail'
    return action === 'signup' || action === 'provider'
  }),
)
const value = computed(() => state.result.secret ?? state.result.codes?.join('\n'))
watch(
  () => state.snapshot,
  async (snapshot) => {
    // The callback clears the session before redemption. The destination guard loads it.
    if (!signIn || !snapshot?.account) return
    session.clear()
    await navigateTo(back)
  },
)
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
  >
    <template #logo>
      <p class="flex items-center justify-center gap-2 font-semibold"><GiftMark />{{ productName }}</p>
    </template>
  </CustomSignIn>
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
      <div @click.capture="rememberTrigger">
        <CustomAccountActions
          :commands="commands"
          :labels="labels"
          :pending="state.pending"
          @choose="state.choose"
        />
      </div>
      <CustomAccountDeletion
        v-if="mode === 'return' && state.selected?.action === 'deletion'"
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
    <AccountDialog :state="state" :labels="labels" :value="value" :trigger="trigger" />
  </section>
</template>
