// SPDX-License-Identifier: Apache-2.0

import { expect, type Page } from '@playwright/test'

const wrongName = /\b(?:wishlist|my-?wishes(?:\.de)?)\b/i // name-ok: detect the former product name in translations
const developerTool = /\b(?:mise|task)\b/i
const sourceBuild =
  /\b(?:from (?:the )?source(?: code)?|source[- ]builds?|(?:build|compile) (?:the )?source(?: code)?|aus (?:dem )?quell(?:code|text)|aus (?:den )?quellen|(?:selbst|selber) (?:bauen|kompilieren)|quell(?:code|text) (?:bauen|kompilieren))\b/i

export function checkLandingCopy(locale: string, messages: Record<string, string>) {
  const findings: string[] = []
  for (const [field, value] of Object.entries(messages)) {
    // Strip individual URLs so a second name in the same sentence still counts.
    const text = value.replace(/https?:\/\/[^\s<>"'`]+/gi, '').replace(/\s+/g, ' ')
    if (wrongName.test(text.replace(/`my-wishes(?: [^`]+)?`/g, ''))) {
      findings.push(`${locale} ${field}: product name`)
    }
    if (developerTool.test(text) || sourceBuild.test(text)) {
      findings.push(`${locale} ${field}: developer instructions`)
    }
  }
  return findings
}

export async function landingMessages(page: Page) {
  return await page.evaluate(() => {
    const result: Record<string, string> = { body: document.body.innerText, title: document.title }
    const elements = document.querySelectorAll('meta[content], [aria-label], [alt], [title], [placeholder]')
    for (const [index, element] of elements.entries()) {
      for (const attr of ['content', 'aria-label', 'alt', 'title', 'placeholder']) {
        const value = element.getAttribute(attr)
        if (value) result[`${element.localName}[${index}].${attr}`] = value
      }
    }
    return result
  })
}

export async function expectLandingCopy(page: Page, locale: string) {
  const messages = await landingMessages(page)
  expect(checkLandingCopy(locale, messages)).toEqual([])
  expect(Object.values(messages).join(' ')).not.toContain('{productName}')
  await expect(page.getByRole('banner')).toContainText('My Wishes')
  await expect(page.getByRole('contentinfo')).toContainText('My Wishes')
  await expect(page.locator('meta[property="og:site_name"]')).toHaveAttribute('content', 'My Wishes')
  await expect(page.locator('meta[property="og:title"]')).toHaveAttribute('content', await page.title())
}
