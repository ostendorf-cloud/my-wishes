<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { productName } from '#shared/brand'

// A page without the shell: sign-in, signup and the page of a guest. Language and theme float small
// at the top right, with no bar.
useFocusMainHeading()
const route = useRoute()
const { locale } = useI18n()
const login = computed(() => pathBelowLocale(route.path, [locale.value]) === '/login')
</script>

<template>
  <div class="flex min-h-dvh flex-col">
    <SkipLink />
    <div class="fixed top-3 right-3 z-50 sm:top-4 sm:right-4">
      <ControlBar />
    </div>
    <main id="main" tabindex="-1" class="w-full flex-1 p-4 pt-16 outline-none md:pt-24">
      <p :class="{ 'justify-center': login }" class="mb-8 flex items-center gap-2 font-semibold">
        <GiftMark />
        {{ productName }}
      </p>
      <slot />
    </main>
    <footer class="p-4">
      <LegalLinks />
    </footer>
    <UiToaster />
  </div>
</template>
