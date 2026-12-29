// SPDX-License-Identifier: Apache-2.0
export function useAccountLinks() {
  const { t } = useI18n()
  const localePath = useLocalePath()
  return computed(() => [
    { to: localePath('/account/profile'), label: t('accounts.profile') },
    { to: localePath('/account/security'), label: t('accounts.security') },
    { to: localePath('/account/api-keys'), label: t('accounts.apiKeys') },
  ])
}
