<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { Globe, Moon } from '@lucide/vue'
import type { AccountPanel } from '#ui/account-page'
import { useAccounts, type AccountConfig, type Command } from '#ui/accounts'
import { settingsLabels } from '#ui/settings'

// Your account: everything that belongs to the signed-in person. One account state serves the page and
// its panels. The open panel is in the address as `?panel=<name>`.
const { $accounts } = useNuxtApp()
const session = useSessionStore()
const generation = session.generation
const owner = session.owner!.id
const route = useRoute()
const router = useRouter()
const localePath = useLocalePath()
const { t, locale } = useI18n()
const { languages, choose } = useLanguageChoice()
const labels = useAccountLabels(true)

const panel = computed(() => accountPanel(route.query.panel))
const binding = useAccountSession($accounts)
const config: AccountConfig = {
  ...binding.config,
  // A provider returns to the panel that is open when the person goes there.
  get returnTo() {
    return router.resolve(localePath('/account' + (panel.value ? '/' + panel.value : ''))).href
  },
}
const actions = { confirmationMail: true, apiKeys: true, deletion: true }
const state = useAccounts(
  config,
  () => labels.value,
  () => actions,
  undefined,
  undefined,
  () => locale.value,
)
const account = computed(() =>
  state.snapshot?.account?.id === owner && generation === session.generation
    ? state.snapshot.account
    : undefined,
)
const methods = computed(() => state.snapshot?.methods)

watch(
  () => state.snapshot,
  async (snapshot) => {
    if (!snapshot || generation !== session.generation || session.owner?.id !== owner) return
    if (snapshot.account?.id !== owner || !snapshot.methods) {
      session.clear()
      await navigateTo(localePath('/login'))
      return
    }
    if (!binding.current()) return
    session.updateProfile(snapshot.account)
    session.owner = {
      ...session.owner,
      email: snapshot.account.email,
      has_password: snapshot.methods.password_set,
      totp_enabled: snapshot.methods.totp_enabled,
    }
  },
)

const panelActions = {
  passkeys: ['register_passkey', 'remove_passkey'],
  password: ['change_password'],
  'second-factor': ['setup_totp', 'regenerate_codes', 'disable_totp'],
  'linked-sign-ins': ['unlink_oidc'],
  'api-keys': ['create_api_key', 'revoke'],
} as const satisfies Partial<Record<AccountPanel, readonly Command['action'][]>>
type ActionPanel = keyof typeof panelActions
const actionPanels = Object.keys(panelActions) as ActionPanel[]

function commands(name: ActionPanel) {
  const wanted: readonly Command['action'][] = panelActions[name]
  return state.choices.filter(({ action }) => {
    if (action === 'change_password' && !methods.value?.password_set) return false
    if (action === 'setup_totp' && methods.value?.totp_enabled) return false
    return wanted.includes(action)
  })
}
/** What a command is about, without the internal IDs that tell two entries apart for the server. */
function detail(command: Command) {
  const snapshot = state.snapshot
  if (command.action === 'revoke') {
    const key = snapshot?.keys.find(({ id }) => id === command.target)
    return key && [key.name, key.scope, created(key.created_at)].filter(Boolean).join(' · ')
  }
  if (command.action === 'remove_passkey') {
    return created(snapshot?.passkeys.find(({ id }) => id === command.target)?.created_at)
  }
  if (command.action === 'unlink_oidc') {
    const identity = methods.value?.identities.items.find(
      (item) => item.subject === command.subject && item.issuer === command.issuer,
    )
    return [identity?.provider?.display_name ?? labels.value.unknownProvider, identity?.email]
      .filter(Boolean)
      .join(' · ')
  }
  return undefined
}
function created(value?: string) {
  return value && Number.isFinite(Date.parse(value))
    ? t('account.created', { date: formatDateTime(value, locale.value) })
    : ''
}
const selectedDetail = computed(() => state.selected && detail(state.selected))

const providers = computed(() =>
  (state.snapshot?.offered.providers ?? []).map(({ id, display_name, kind }) => ({
    id,
    name: display_name,
    kind,
  })),
)
function connect(id: string) {
  const command = state.choices.find((c) => c.action === 'link_oidc' && c.target === id)
  if (command) state.choose(command)
}
const canVerify = computed(
  () =>
    session.owner?.email_confirmation_enabled &&
    state.snapshot?.deletion?.email_confirmation_required === false &&
    !state.snapshot.deletion.pending,
)

const panels = computed(() => {
  const snapshot = state.snapshot
  const on = methods.value
  if (!account.value || !snapshot || !on) return {}
  const linked = on.identities.items.map(
    ({ provider }) => provider?.display_name ?? labels.value.unknownProvider,
  )
  const { deletion } = snapshot
  return {
    profile: { label: t('account.editProfile') },
    passkeys: commands('passkeys').length
      ? { label: t('account.passkeys'), summary: snapshot.passkeys.length ? '' : labels.value.emptyPasskeys }
      : undefined,
    password: on.password_set
      ? { label: labels.value.password, summary: t('account.passwordSet') }
      : undefined,
    'second-factor': { label: t('account.secondFactor'), summary: t('account.secondFactorText') },
    'linked-sign-ins':
      linked.length || providers.value.length || !on.password_set
        ? { label: t('account.linked'), summary: linked.join(', ') || t('account.linkedNone') }
        : undefined,
    'api-keys': {
      label: labels.value.apiKeys,
      summary: t('account.keyCount', { n: snapshot.keys.length }, snapshot.keys.length),
    },
    delete: deletion
      ? {
          label: labels.value.deletion,
          summary: deletion.pending
            ? t('account.deletePending')
            : deletion.email_confirmation_required
              ? t('account.deleteByEmail')
              : t('account.deleteNow'),
        }
      : undefined,
  }
})

const result = computed(() => state.result.secret ?? state.result.codes?.join('\n'))
const verified = ref(false)
const value = computed(() => (verified.value ? result.value : undefined))
const open = computed(() => !!panel.value)
watch(panel, () => {
  // An undisclosed value waits for the next panel, until the person closes it.
  if (!result.value) state.dismiss()
  // Another tab can have changed the session while the drafts of this page were closed.
  if (open.value && !binding.current()) location.reload()
})
watch([open, result], async ([active, secret], [wasActive], onCleanup) => {
  verified.value = false
  if (!active || !secret) return
  let stale = false
  onCleanup(() => {
    stale = true
  })
  // On Forward, keep the dialog closed until the server confirms the owner.
  const sameOwner = wasActive || (await binding.verifyOwner())
  if (stale) return
  if (!sameOwner || !binding.current()) {
    state.dismiss()
    location.reload()
    return
  }
  verified.value = true
})

const trigger = ref<HTMLElement>()
function rememberTrigger(event: MouseEvent) {
  if (event.target instanceof Element) trigger.value = event.target.closest('button') ?? undefined
}
// The panel unmounts its content when it closes. The editor moves into it and back, so a draft stays.
const profileTarget = useTemplateRef<HTMLElement>('profileTarget')
</script>

<template>
  <div>
    <!-- The sheet around the second factor replaces the `data-state` of the switch with its own, and the
      track loses its color. `aria-checked` still holds the value. -->
    <CustomAccountPage
      class="[&_[role=switch]]:bg-input [&_[role=switch][aria-checked=true]]:bg-primary"
      :labels="{
        title: t('account.title'),
        description: t('account.lead'),
        signIn: t('account.signIn'),
        devices: t('account.devices'),
        appearance: t('account.appearance'),
        data: t('account.data'),
        close: labels.dismiss,
        loading: labels.pending,
        empty: labels.signedOut,
        retry: labels.retry,
      }"
      :profile="
        account && {
          id: account.id,
          name: accountName(account),
          email: account.email,
          pictureUrl: account.pictureUrl,
        }
      "
      :panels="panels"
      :second-factor-enabled="methods?.totp_enabled"
      :loading="!state.snapshot && !state.failed"
      :error="!state.snapshot && state.failed ? state.message : undefined"
      @retry="state.reload()"
    >
      <template #profile>
        <p role="status" class="empty:hidden">{{ state.message }}</p>
        <div ref="profileTarget" />
        <div v-if="canVerify" class="grid justify-items-start gap-3 border-t pt-4">
          <p class="text-sm text-muted-foreground">{{ t('accounts.verifyHelp') }}</p>
          <UiButton
            variant="outline"
            class="min-h-11"
            :disabled="state.pending"
            @click="state.sendConfirmationMail()"
            >{{ labels.sendMail }}</UiButton
          >
        </div>
      </template>

      <template v-for="name in actionPanels" :key="name" #[name]>
        <div class="grid min-w-0 grid-cols-1 gap-4" @click.capture="rememberTrigger">
          <template v-if="name === 'api-keys'">
            <p class="text-sm text-muted-foreground">{{ t('tokens.lead') }}</p>
            <p v-if="!state.snapshot?.keys.length">{{ labels.emptyKeys }}</p>
          </template>
          <p v-else-if="name === 'password'">
            {{ t('settings.passwordHelp') }}
            <NuxtLink class="underline" :to="{ query: { ...route.query, panel: 'api-keys' } }">{{
              t('settings.manageTokens')
            }}</NuxtLink>
          </p>
          <p v-else-if="name === 'second-factor' && methods?.totp_enabled">
            {{ labels.remaining }} {{ methods.recovery_codes_remaining }}
          </p>
          <template v-else-if="name === 'linked-sign-ins' && methods">
            <CustomAccountProviders
              :identities="methods.identities.items"
              :unknown-provider="labels.unknownProvider"
              :manage="t('sessions.manage')"
            />
            <p v-if="!methods.identities.items.length">{{ t('account.linkedNone') }}</p>
            <p v-if="!methods.password_set">{{ t('accounts.providerPassword') }}</p>
          </template>
          <p role="status" class="empty:hidden">{{ state.selected ? '' : state.message }}</p>
          <ApiKeyList
            v-if="name === 'api-keys'"
            :keys="state.snapshot?.keys ?? []"
            :commands="commands(name)"
            :labels="labels"
            :pending="state.pending"
            @choose="state.choose"
          />
          <CustomAccountActions
            v-else
            :commands="commands(name)"
            :labels="labels"
            :pending="state.pending"
            @choose="state.choose"
            ><template #detail="{ command }"
              ><span class="wrap-anywhere break-normal">{{ detail(command) }}</span></template
            ></CustomAccountActions
          >
          <ConnectProgram v-if="name === 'api-keys'" />
          <CustomSignInButtons
            v-if="name === 'linked-sign-ins' && providers.length"
            :providers="providers"
            :label="labels.connectProvider"
            :disabled="state.pending"
            @choose="connect"
          />
          <section
            v-if="name === 'api-keys'"
            id="refused-calls"
            class="grid min-w-0 gap-3 border-t pt-4 wrap-anywhere"
          >
            <div>
              <h3 class="font-semibold">{{ t('tokens.refusedHeading') }}</h3>
              <p class="text-sm text-muted-foreground">{{ t('tokens.refusedText') }}</p>
            </div>
            <SettingsRefusedCalls />
          </section>
        </div>
      </template>

      <template #delete>
        <CustomAccountDeletion
          :labels="labels"
          :locale="locale"
          :state="state"
          :consequences="labels.warning"
        />
      </template>

      <template v-if="account && labels.sessions" #devices>
        <CustomAccountSessions compact :state="state" :labels="labels.sessions" :locale="locale" />
      </template>

      <template v-if="account" #appearance>
        <div
          id="appearance"
          role="group"
          tabindex="-1"
          :aria-label="t('account.appearance')"
          class="scroll-mt-20 divide-y outline-none [&_button]:min-h-11"
          data-ui-account-part="language and appearance"
        >
          <CustomSettingsRow
            v-for="row in [
              { id: 'language', icon: Globe, label: settingsLabels[locale].language },
              { id: 'theme', icon: Moon, label: settingsLabels[locale].theme },
            ]"
            :key="row.id"
            class="flex-wrap py-2 [&>*]:max-w-full [&>*]:basis-auto"
          >
            <div class="flex items-center gap-3 text-sm font-medium">
              <span class="grid size-9 shrink-0 place-items-center rounded-lg bg-muted text-muted-foreground">
                <component :is="row.icon" class="size-4" aria-hidden="true" />
              </span>
              {{ row.label }}
            </div>
            <template #control>
              <CustomLanguageSwitch
                v-if="row.id === 'language'"
                show-name
                :model-value="locale"
                :locales="languages"
                :label="row.label"
                @update:model-value="choose"
              />
              <CustomThemeSwitch
                v-else
                inline
                :label="row.label"
                :light-label="settingsLabels[locale].light"
                :dark-label="settingsLabels[locale].dark"
                :system-label="settingsLabels[locale].system"
              />
            </template>
          </CustomSettingsRow>
        </div>
        <div hidden>
          <Teleport :to="profileTarget" :disabled="!profileTarget">
            <CustomProfileEditor
              v-if="labels.editor"
              :account="account"
              :state="state"
              :labels="labels.editor"
              :cancel="labels.cancel"
            />
          </Teleport>
        </div>
      </template>
    </CustomAccountPage>
    <AccountDialog
      :state="state"
      :labels="labels"
      :value="value"
      :open="open"
      :detail="selectedDetail"
      :trigger="trigger"
    />
  </div>
</template>
