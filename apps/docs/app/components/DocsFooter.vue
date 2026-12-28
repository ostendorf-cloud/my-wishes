<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import type { AppVersion } from '#ui/app-version'

const { t } = useI18n()
const duxt = useDuxtConfig()
const consent = useDuxtConsent()
const localeLink = useDuxtLink()

const { appVersion: value } = useRuntimeConfig().public
const version = computed<AppVersion>(() =>
  value === 'dev'
    ? { kind: 'build', value, label: t('footer.build', { value }) }
    : {
        kind: 'release',
        value,
        label: t('footer.version', { value }),
        releaseNotesUrl: `https://github.com/ostendorf-cloud/my-wishes/releases/tag/v${value}`,
      },
)
</script>

<template>
  <CustomSiteFooter
    class="mt-16 print:hidden"
    container-class="max-w-(--duxt-container-width)"
    :copyright="duxt.footer?.copyright ?? ''"
    :version="version"
    :imprint-url="duxt.legal?.imprint"
    :privacy-url="duxt.legal?.privacyPolicy"
    :imprint-label="t('duxt.footer.legal.imprint')"
    :privacy-label="t('duxt.footer.legal.privacyPolicy')"
    :legal-label="t('footer.legalLabel')"
    :docs-label="t('duxt.nav.docs')"
    :links-label="duxt.title"
    repository-label=""
  >
    <NuxtLink :to="localeLink('/')" :aria-label="duxt.logo?.alt || duxt.title">
      <DuxtBrand size="sm" />
    </NuxtLink>
    <a :href="duxt.layerHomepage ?? duxt.layerRepository" target="_blank" rel="noopener">
      {{ t('duxt.footer.poweredBy') }} duxt
    </a>
    <button v-if="consent.connected.value" type="button" @click="consent.open()">
      {{ t('duxt.footer.consent') }}
    </button>
  </CustomSiteFooter>
</template>
