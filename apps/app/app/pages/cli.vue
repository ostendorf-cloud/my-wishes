<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { apiBase } from '@my-wishes/api-client'
definePageMeta({ layout: 'blank' })
const { t, locale } = useI18n()
const localePath = useLocalePath()
const { $settings } = useNuxtApp()
const server = apiBase($settings.api_url)
const quoted = server.replaceAll("'", "'\\''")
const install = 'brew install ostendorf-cloud/tap/my-wishes'
const commands = [
  `my-wishes context create home --server '${quoted}'`,
  'my-wishes whoami',
  'my-wishes lists list',
].join('\n')
useHead({ title: () => t('cli.title') })
</script>
<template>
  <CustomPageFrame kind="reading">
    <article class="grid min-w-0 gap-5">
      <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('cli.title') }}</h1>
      <h2 class="text-lg font-semibold">{{ t('cli.install') }}</h2>
      <code class="break-words rounded-md bg-muted p-3">{{ install }}</code>
      <p>
        <a
          class="underline"
          href="https://github.com/ostendorf-cloud/my-wishes/releases/latest"
          rel="noopener noreferrer"
          >{{ t('cli.download') }}</a
        >
        {{ t('cli.unpack') }}
      </p>
      <h2 class="text-lg font-semibold">{{ t('cli.connect') }}</h2>
      <p>
        <NuxtLink class="underline" :to="localePath({ path: '/account', query: { panel: 'api-keys' } })">{{
          t('cli.keys')
        }}</NuxtLink>
        {{ t('cli.prompt') }}
      </p>
      <pre
        class="min-w-0 rounded-md bg-muted p-3 break-all whitespace-pre-wrap"
      ><code>{{ commands }}</code></pre>
      <a
        v-if="$settings.docs_url"
        class="underline"
        :href="`${$settings.docs_url}/${locale}/reference/command-line`"
        >{{ t('cli.reference') }}</a
      >
    </article>
  </CustomPageFrame>
</template>
