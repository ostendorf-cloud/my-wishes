<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { productName } from '#shared/brand'

// The menu of the owner leads to Your account and signs out. The shared menu always has an entry for
// settings. My Wishes has none of its own, so the entry opens the language and the appearance.
const { t } = useI18n()
const localePath = useLocalePath()
const session = useSessionStore()
const route = useRoute()
watch(
  () => session.owner?.id,
  (id) => {
    // Your account loads the profile itself through useAccounts.
    if (!id || session.profile || route.path.replace(/\/$/, '') === localePath('/account')) return
    const here = route.fullPath
    void session.loadProfile(id, () => {
      if (route.fullPath === here) void navigateTo({ path: localePath('/login'), query: { return_to: here } })
    })
  },
  { immediate: true },
)
const notify = useNotify()
useFocusMainHeading()

// The modal menu hides the shell from screen readers. Keep keyboard focus out of it too.
const shell = ref<HTMLElement>()
let observer: MutationObserver | undefined
onMounted(() => {
  observer = new MutationObserver((records) => {
    for (const { target } of records) {
      if (target instanceof HTMLElement && target.parentElement === shell.value)
        target.inert = target.getAttribute('aria-hidden') === 'true'
    }
  })
  if (shell.value) observer.observe(shell.value, { subtree: true, attributeFilter: ['aria-hidden'] })
})
onUnmounted(() => observer?.disconnect())

async function signOut() {
  try {
    await session.signOut()
    await navigateTo(localePath('/login'))
  } catch {
    notify.error(t('auth.signOutFailed'))
  }
}
</script>

<template>
  <div ref="shell" class="flex min-h-dvh flex-col">
    <SkipLink />
    <header class="border-b bg-card">
      <!-- Below md the links take a second row of their own, so the first one holds the name and the buttons. -->
      <div class="flex flex-wrap items-center gap-x-2 gap-y-2 p-3 md:gap-x-4">
        <NuxtLink :to="localePath('/')" class="flex items-center gap-2 font-semibold">
          <GiftMark />
          {{ productName }}
        </NuxtLink>
        <nav class="order-last w-full md:order-none md:w-auto md:flex-1" :aria-label="productName">
          <NuxtLink
            :to="localePath('/')"
            class="inline-flex min-h-11 items-center rounded-sm px-2 text-sm underline-offset-4 hover:underline md:min-h-9"
          >
            {{ t('nav.lists') }}
          </NuxtLink>
        </nav>
        <div class="ml-auto flex items-center gap-2 md:ml-0 md:gap-4">
          <CustomUserMenu
            v-if="session.owner"
            variant="button"
            :account-id="session.owner.id"
            :name="accountName(session.profile) || session.owner.email"
            :picture-url="session.profile?.pictureUrl"
            :account-navigation="{
              accountTo: localePath('/account'),
              settingsTo: { path: localePath('/account'), hash: '#appearance' },
              label: t('account.title'),
            }"
            :labels="{
              menu: t('nav.userMenu'),
              language: t('accounts.language'),
              theme: t('preferences.theme'),
              light: t('theme.light'),
              dark: t('theme.dark'),
              system: t('theme.system'),
              settings: t('account.appearance'),
              signOut: t('auth.signOut'),
            }"
            @sign-out="signOut"
          />
        </div>
      </div>
    </header>
    <main id="main" tabindex="-1" class="w-full flex-1 p-4 outline-none md:py-8">
      <slot />
    </main>
    <footer class="border-t bg-card p-4">
      <LegalLinks />
    </footer>
    <UiToaster />
  </div>
</template>
