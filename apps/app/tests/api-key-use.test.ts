// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { apiKeyUse } from '../app/utils/api-key-use'

// Local times, so the days hold in every time zone the tests run in.
const now = new Date(2027, 0, 2, 0, 5)
const at = (...time: [number, number, number, number, number]) => new Date(...time).toISOString()

describe.each([
  ['en-US', 'Jan 1, 2027', 'Jan 2, 2026'],
  ['de-DE', '01.01.2027', '02.01.2026'],
])('the last use of a key in %s', (locale, yesterday, lastYear) => {
  it.each([undefined, null])('%s is never', (value) => {
    expect(apiKeyUse(value, locale, now)).toBe('never')
  })
  it('is today for a time on the local day', () => {
    expect(apiKeyUse(at(2027, 0, 2, 0, 0), locale, now)).toBe('today')
    expect(apiKeyUse(at(2027, 0, 2, 0, 5), locale, now)).toBe('today')
  })
  it('is the date of the day before, ten minutes earlier', () => {
    expect(apiKeyUse(at(2027, 0, 1, 23, 55), locale, now)).toEqual({ date: yesterday })
  })
  it('is the date for the same day a year earlier', () => {
    expect(apiKeyUse(at(2026, 0, 2, 0, 5), locale, now)).toEqual({ date: lastYear })
  })
  it('is open for a value that is no time', () => {
    expect(apiKeyUse('soon', locale, now)).toBeUndefined()
  })
})
