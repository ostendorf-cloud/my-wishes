<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { apiBase } from '@my-wishes/api-client'

const { t, locale } = useI18n()
const { $settings } = useNuxtApp()
const notify = useNotify()
const base = apiBase($settings.api_url)
const server = /^[\w.:/-]+$/.test(base) ? base : "'" + base.replaceAll("'", "'\\''") + "'"
const tabs = computed(() => [
  {
    id: 'terminal',
    label: t('program.terminal'),
    intro: t('program.terminalIntro', { command: 'my-wishes' }),
    link: t('program.terminalLink'),
    path: 'reference/command-line',
    steps: [
      [t('program.install'), 'brew install ostendorf-cloud/tap/my-wishes'],
      [t('program.connect'), 'my-wishes context create home --server ' + server],
      [t('program.try'), 'my-wishes lists list'],
    ] as const,
  },
  {
    id: 'mcp',
    label: t('program.mcp'),
    intro: t('program.mcpIntro'),
    link: t('program.mcpLink'),
    path: 'guides/connect-an-assistant-with-an-api-token',
    steps: [
      [t('program.address'), mcpEndpoint($settings.api_url, location.origin)],
      [t('program.header'), 'Authorization: Bearer ' + t('program.placeholder')],
    ] as const,
  },
])
async function copy(value: string) {
  try {
    await navigator.clipboard.writeText(value)
    notify.success(t('program.copied'))
  } catch {
    notify.error(t('list.shareCopyFailed'))
  }
}
</script>
<template>
  <section class="grid min-w-0 gap-3 border-t pt-4">
    <h3 class="font-semibold">{{ t('program.heading') }}</h3>
    <UiTabs default-value="terminal" class="min-w-0">
      <UiTabsList class="max-w-full" :aria-label="t('program.heading')">
        <UiTabsTrigger v-for="tab in tabs" :key="tab.id" :value="tab.id" class="px-2 text-xs sm:text-sm">{{
          tab.label
        }}</UiTabsTrigger>
      </UiTabsList>
      <UiTabsContent v-for="tab in tabs" :key="tab.id" :value="tab.id" class="grid min-w-0 gap-4 text-sm">
        <p class="text-muted-foreground">{{ tab.intro }}</p>
        <ol class="grid min-w-0 gap-4">
          <li v-for="([label, value], i) in tab.steps" :key="value" class="flex min-w-0 gap-3">
            <span class="grid size-6 shrink-0 place-items-center rounded-full bg-muted font-medium">{{
              i + 1
            }}</span>
            <div class="grid min-w-0 flex-1 gap-2">
              <span>{{ label }}</span>
              <div class="flex min-w-0 items-center gap-2 rounded-lg border bg-background p-2 pl-3">
                <div tabindex="0" class="min-w-0 flex-1 overflow-x-auto text-xs whitespace-nowrap sm:text-sm">
                  <code>{{ value }}</code>
                </div>
                <UiButton
                  type="button"
                  variant="outline"
                  size="sm"
                  :aria-label="t('program.copyStep', { step: i + 1 })"
                  @click="copy(value)"
                  >{{ t('program.copy') }}</UiButton
                >
              </div>
            </div>
          </li>
        </ol>
        <a
          v-if="$settings.docs_url"
          class="justify-self-start underline underline-offset-4"
          :href="`${$settings.docs_url}/${locale}/${tab.path}`"
          >{{ tab.link }} <span aria-hidden="true">↗</span></a
        >
      </UiTabsContent>
    </UiTabs>
  </section>
</template>
