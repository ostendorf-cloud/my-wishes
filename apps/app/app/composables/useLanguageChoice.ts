// SPDX-License-Identifier: Apache-2.0
import { storeLocale } from '#ui/locale'
export function useLanguageChoice() {
  const { t, locale, locales, setLocale } = useI18n()

  const languages = computed(() =>
    locales.value.map((item) => ({ code: item.code, name: item.name ?? item.code })),
  )
  const languageLabel = computed(() =>
    t('preferences.languageNow', {
      name: languages.value.find((item) => item.code === locale.value)?.name ?? locale.value,
    }),
  )

  function choose(code: string) {
    storeLocale(code)
    void setLocale(code as typeof locale.value)
  }
  return { locale, languages, languageLabel, choose }
}
