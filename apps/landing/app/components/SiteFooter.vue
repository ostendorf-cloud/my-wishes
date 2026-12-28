<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { productName } from '#shared/brand'

import type { AppVersion } from '#ui/app-version'

// The shared footer of the library with the content of this site. A link shows when its address is
// set: the legal pages have no default, so a fresh installation links none.
const { t } = useI18n()
const links = useSiteLinks()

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
    :version="version"
    :copyright="t('footer.tagline')"
    :repository-url="links.repository ?? ''"
    :imprint-url="links.imprint ?? ''"
    :privacy-url="links.privacy ?? ''"
    :repository-label="t('footer.repository')"
    :docs-label="t('footer.docs')"
    :imprint-label="t('footer.imprint')"
    :privacy-label="t('footer.privacy')"
    :links-label="t('footer.label')"
    :legal-label="t('footer.legalLabel')"
  >
    <span class="flex items-center gap-2 text-base font-semibold text-foreground">
      <GiftMark />
      {{ productName }}
    </span>
  </CustomSiteFooter>
</template>
