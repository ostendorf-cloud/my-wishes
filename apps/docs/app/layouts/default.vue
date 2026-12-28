<!-- SPDX-License-Identifier: Apache-2.0 -->
<!-- Keep the default layout in sync with @kirchdev/duxt when updating the layer. -->
<template>
  <div class="flex min-h-[100dvh] flex-col bg-background text-foreground">
    <DuxtSkipLink />

    <DuxtProgress />
    <DuxtShortcuts />

    <DuxtAnnouncements placement="above-header" />

    <DuxtHeader />

    <DuxtAnnouncements placement="below-header" />

    <main id="duxt-main" tabindex="-1" class="flex-1 outline-none">
      <slot />
    </main>
    <DocsFooter />

    <UiToaster position="bottom-right" />
  </div>
</template>
