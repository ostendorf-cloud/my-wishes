<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { productName } from '#shared/brand'

// The owner menu holds preferences, settings and sign-out.
const { locale, languages, choose } = useLanguageChoice()
const { t } = useI18n()
const localePath = useLocalePath()
const session = useSessionStore()
const links = useAccountLinks()
const route = useRoute()
watch(
  () => session.owner?.id,
  (id) => {
    // The editor loads its own profile through useAccounts.
    if (!id || session.profile || route.path === localePath('/account/profile')) return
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
      <div class="mx-auto flex max-w-4xl flex-wrap items-center gap-x-2 gap-y-2 p-3 md:gap-x-4">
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
            :name="session.profile?.displayName || session.owner.email"
            :picture-url="session.profile?.pictureUrl"
            :model-value="locale"
            :locales="languages"
            :labels="{
              menu: t('nav.userMenu'),
              language: t('accounts.language'),
              theme: t('preferences.theme'),
              light: t('theme.light'),
              dark: t('theme.dark'),
              system: t('theme.system'),
              settings: t('nav.settings'),
              signOut: t('auth.signOut'),
            }"
            @update:model-value="choose"
            @sign-out="signOut"
          >
            <UiDropdownMenuLabel v-if="session.profile?.displayName" class="break-all font-normal">{{
              session.owner.email
            }}</UiDropdownMenuLabel>
            <UiDropdownMenuItem v-for="link in links" :key="link.to" as-child>
              <NuxtLink :to="link.to">{{ link.label }}</NuxtLink>
            </UiDropdownMenuItem>
          </CustomUserMenu>
        </div>
      </div>
    </header>
    <main id="main" tabindex="-1" class="mx-auto w-full max-w-4xl flex-1 p-4 outline-none md:py-8">
      <slot />
    </main>
    <footer class="border-t bg-card p-4">
      <div class="mx-auto max-w-4xl"><LegalLinks /></div>
    </footer>
    <UiToaster />
  </div>
</template>
