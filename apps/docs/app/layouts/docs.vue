<!-- SPDX-License-Identifier: Apache-2.0 -->
<!-- Keep the docs layout in sync with @kirchdev/duxt when updating the layer. -->
<script setup lang="ts">
const { locale } = useI18n()
const { data: navigation, refresh } = await useDuxtNavigation()

// Duxt 0.29 can read the previous translation when the navigation key changes.
// Refresh the shared tree once the layer has updated its collection for the new locale.
watch(locale, () => refresh(), { flush: 'post' })

const { visible, controls } = useDuxtSidebar(navigation)

// The header reads this to leave search and the version to the sidebar head.
provide(duxtSidebarHeadKey, controls)
const headerOffset = 'calc(3.75rem + var(--duxt-announcement-height, 0px))'
</script>

<template>
  <div
    class="flex min-h-[100dvh] flex-col bg-background text-foreground"
    :style="{ '--duxt-header-offset': headerOffset }"
  >
    <DuxtSkipLink />

    <DuxtProgress />
    <DuxtShortcuts />

    <DuxtAnnouncements placement="above-header" />

    <DuxtHeader />

    <DuxtAnnouncements placement="below-header" />

    <div class="mx-auto flex w-full max-w-(--duxt-container-width) flex-1 gap-8 px-4 lg:px-8">
      <div v-if="visible" data-duxt-sidebar-column class="hidden w-64 shrink-0 lg:-ms-4 lg:block">
        <div
          class="sticky top-[var(--duxt-header-offset)] flex h-[calc(100vh-var(--duxt-header-offset))] flex-col pt-4"
        >
          <DuxtSidebar :label="$t('duxt.nav.docs')" />
        </div>
      </div>

      <div data-duxt-content-column class="flex min-w-0 flex-1 flex-col [&>footer]:px-0">
        <main id="duxt-main" tabindex="-1" class="flex min-w-0 flex-1 outline-none">
          <slot />
        </main>

        <DocsFooter />
      </div>
    </div>

    <UiToaster position="bottom-right" />
  </div>
</template>
