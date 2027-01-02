// SPDX-License-Identifier: Apache-2.0

/**
 * When a key was last used: `never`, `today` or the date of an earlier use in the given locale. The day is
 * the one in the time zone of the browser. Gives `undefined` for a value that is no time.
 */
export function apiKeyUse(
  lastUsedAt: string | null | undefined,
  locale: string,
  now = new Date(),
): 'never' | 'today' | { date: string } | undefined {
  if (!lastUsedAt) return 'never'
  const used = new Date(lastUsedAt)
  if (Number.isNaN(used.getTime())) return undefined
  const day = new Intl.DateTimeFormat(locale, { dateStyle: 'medium' })
  const date = day.format(used)
  return date === day.format(now) ? 'today' : { date }
}
