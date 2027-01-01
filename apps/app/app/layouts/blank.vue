<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { productName } from '#shared/brand'

// A page without the shell: sign-in, signup and the page of a guest. Language and theme float small
// at the top right, with no bar.
useFocusMainHeading()
const route = useRoute()
const { locale } = useI18n()
const below = computed(() => pathBelowLocale(route.path, [locale.value]))
</script>

<template>
  <div class="flex min-h-dvh flex-col">
    <SkipLink />
    <div class="fixed top-3 right-3 z-50 sm:top-4 sm:right-4">
      <ControlBar />
    </div>
    <main id="main" tabindex="-1" class="w-full flex-1 p-4 pt-16 outline-none md:pt-24">
      <!-- The name lines up with the frame of the page. The sign-in shows it above its heading. -->
      <div
        v-if="below !== '/login'"
        class="mx-auto mb-8 w-full"
        :class="below?.startsWith('/s/') ? 'max-w-[1280px]' : 'max-w-prose'"
      >
        <p class="flex items-center gap-2 font-semibold">
          <GiftMark />
          {{ productName }}
        </p>
      </div>
      <slot />
    </main>
    <footer class="p-4">
      <LegalLinks />
    </footer>
    <UiToaster />
  </div>
</template>
