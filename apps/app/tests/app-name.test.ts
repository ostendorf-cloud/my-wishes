// SPDX-License-Identifier: Apache-2.0

import { expect, test } from 'vitest'
import de from '../i18n/locales/de-DE.json'
import en from '../i18n/locales/en-US.json'
import { productName } from '../shared/brand'

test('both app titles use the brand name', () => {
  expect(en.app.name).toBe(productName)
  expect(de.app.name).toBe(productName)
})
