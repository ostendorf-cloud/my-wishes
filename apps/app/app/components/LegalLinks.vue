<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The links of the footer: the imprint, the privacy policy and the documentation. The first two are
// the pages of the landing page or any other address, the documentation opens in the language of the
// page. A link shows when the settings name its address and opens in a new tab.
const { t, locale } = useI18n()
const { $settings } = useNuxtApp()

const links = computed(() =>
  [
    { href: $settings.imprint_url, label: t('legal.imprint') },
    { href: $settings.privacy_url, label: t('legal.privacy') },
    { href: $settings.docs_url && `${$settings.docs_url}/${locale.value}/`, label: t('legal.docs') },
  ].filter((link): link is { href: string; label: string } => link.href !== null),
)
</script>

<template>
  <nav v-if="links.length > 0" :aria-label="t('legal.label')">
    <ul class="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
      <li v-for="link in links" :key="link.href">
        <a
          :href="link.href"
          target="_blank"
          rel="noopener noreferrer"
          class="inline-block min-h-6 rounded-sm underline underline-offset-4 hover:text-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          {{ link.label }}<span class="sr-only"> {{ t('legal.newTab') }}</span>
        </a>
      </li>
    </ul>
  </nav>
</template>
