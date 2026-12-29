<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import type { AppVersion } from '#ui/app-version'

// The links of the footer: the imprint, the privacy policy and the documentation. The first two are
// the pages of the landing page or any other address, the documentation opens in the language of the
// page. A link shows when the settings name its address and opens in a new tab.
const localePath = useLocalePath()
const { t, locale } = useI18n()
const { $settings } = useNuxtApp()

const links = computed(() =>
  [
    { href: $settings.imprint_url, label: t('legal.imprint') },
    { href: $settings.privacy_url, label: t('legal.privacy') },
    { href: $settings.docs_url && `${$settings.docs_url}/${locale.value}/`, label: t('legal.docs') },
  ].filter((link): link is { href: string; label: string } => link.href !== null),
)

const { appVersion: value } = useRuntimeConfig().public
const version = computed<AppVersion>(() =>
  value === 'dev'
    ? { kind: 'build', value, label: t('legal.build', { value }) }
    : {
        kind: 'release',
        value,
        label: t('legal.version', { value }),
        releaseNotesUrl: `https://github.com/ostendorf-cloud/my-wishes/releases/tag/v${value}`,
      },
)
</script>

<template>
  <nav :aria-label="t('legal.label')">
    <ul class="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
      <li>
        <NuxtLink :to="localePath('/cli')" class="underline underline-offset-4">{{
          t('cli.title')
        }}</NuxtLink>
      </li>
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
      <li class="min-w-0"><CustomAppVersion :version="version" /></li>
    </ul>
  </nav>
</template>
