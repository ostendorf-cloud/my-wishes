// SPDX-License-Identifier: Apache-2.0

import { readdirSync, readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

// The colors of the app, the docs and the landing page are hex values in one file. This reads them
// and checks the contrast of every pair that the components use: 4.5:1 for text, 3:1 for the border
// of a control and the focus ring. It also checks that the three sites take their colors from there.
const apps = new URL('../../', import.meta.url)
const read = (path: string) => readFileSync(new URL(path, apps), 'utf8')
const css = read('../packages/theme/tokens.css')
const landingCss = read('landing/app/assets/css/landing.css')

function tokens(selector: string): Record<string, string> {
  const start = css.indexOf(`${selector} {`)
  const block = css.slice(start, css.indexOf('}', start))
  const result: Record<string, string> = {}
  for (const match of block.matchAll(/--([\w-]+):\s*(#[0-9a-fA-F]{6});/g)) {
    result[match[1]!] = match[2]!
  }
  return result
}

function luminance(hex: string): number {
  const channels = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
  const [r, g, b] = channels.map((c) => (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4))
  return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
}

export function contrast(a: string, b: string): number {
  const [light, dark] = [luminance(a), luminance(b)].sort((x, y) => y - x)
  return (light! + 0.05) / (dark! + 0.05)
}

const textPairs: [string, string][] = [
  ['foreground', 'background'],
  ['foreground', 'card'],
  ['card-foreground', 'card'],
  ['popover-foreground', 'popover'],
  ['primary-foreground', 'primary'],
  ['secondary-foreground', 'secondary'],
  ['muted-foreground', 'background'],
  ['muted-foreground', 'card'],
  ['muted-foreground', 'muted'],
  ['accent-foreground', 'accent'],
  ['foreground', 'accent'],
  ['destructive-foreground', 'destructive'],
  ['destructive', 'background'],
  ['destructive', 'card'],
  // The ghost button that deletes an API key, under the pointer.
  ['destructive', 'accent'],
  ['sidebar-foreground', 'sidebar'],
  // The labels and the feature icons of the landing page.
  ['primary', 'background'],
  ['primary', 'card'],
  ['primary', 'muted'],
  ['foreground', 'muted'],
]
/** The color of `over` at `share` on top of `under`, per sRGB channel. */
function blend(over: string, under: string, share: number): string {
  const channel = (hex: string, i: number) => parseInt(hex.slice(i, i + 2), 16)
  return `#${[1, 3, 5]
    .map((i) => Math.round(channel(over, i) * share + channel(under, i) * (1 - share)))
    .map((value) => value.toString(16).padStart(2, '0'))
    .join('')}`
}

/** The share of `primary` at the strongest point of the wash of the hero, from landing.css. */
function washShare(selector: string): number {
  const rule = [...landingCss.matchAll(/^([^\n{}]+) \{([^}]*)\}/gm)].find((m) => m[1] === selector)
  const share = rule?.[2]?.match(/var\(--primary\) (\d+)%/)?.[1]
  if (!share) throw new Error(`landing.css has no wash in the rule ${selector}`)
  return Number(share) / 100
}

const controlPairs: [string, string][] = [
  ['input', 'background'],
  ['input', 'card'],
  ['ring', 'background'],
  ['ring', 'card'],
]

describe.each([
  ['light', ':root', '.hero-backdrop'],
  ['dark', '.dark', '.dark .hero-backdrop'],
])('the %s theme', (_name, selector, hero) => {
  const theme = tokens(selector)

  it('defines every token it checks', () => {
    for (const name of [...textPairs, ...controlPairs].flat()) expect(theme[name], name).toBeDefined()
  })
  it.each(textPairs)('%s on %s has 4.5:1 for text', (foreground, background) => {
    expect(contrast(theme[foreground]!, theme[background]!)).toBeGreaterThanOrEqual(4.5)
  })
  it.each(controlPairs)('%s on %s has 3:1 for a control', (control, background) => {
    expect(contrast(theme[control]!, theme[background]!)).toBeGreaterThanOrEqual(3)
  })
  // axe does not decide the contrast of text on a gradient, so the browser tests do not cover it.
  it.each(['muted-foreground', 'foreground'])('%s on the wash of the hero has 4.5:1', (text) => {
    const wash = blend(theme.primary!, theme.background!, washShare(hero))
    expect(contrast(theme[text]!, wash)).toBeGreaterThanOrEqual(4.5)
  })
})

describe('the dark theme', () => {
  // The outline button of the library fills itself with 30 % of `input` in the dark theme.
  it.each(['background', 'card'])('destructive on an outline button on %s has 4.5:1', (under) => {
    const theme = tokens('.dark')
    const fill = blend(theme.input!, theme[under]!, 0.3)
    expect(contrast(theme.destructive!, fill)).toBeGreaterThanOrEqual(4.5)
  })
})

describe('the two themes', () => {
  it('define the same tokens', () => {
    expect(Object.keys(tokens('.dark')).sort()).toEqual(
      Object.keys(tokens(':root'))
        .filter((k) => k !== 'radius')
        .sort(),
    )
  })
})

describe.each(['app', 'docs', 'landing'])('the %s', (name) => {
  const styles = readdirSync(new URL(`${name}/app/`, apps), { recursive: true, encoding: 'utf8' })
    .filter((file) => /\.(css|vue)$/.test(file))
    .map((file) => ({ file, text: read(`${name}/app/${file}`) }))
  const shared = Object.keys(tokens(':root'))

  it('loads the shared tokens', () => {
    expect(read(`${name}/nuxt.config.ts`)).toMatch(/^\s*css: \[[^\]]*'@my-wishes\/theme\/tokens\.css'/m)
  })
  it('sets no token of its own', () => {
    for (const { file, text } of styles) {
      for (const token of shared) expect(text, file).not.toMatch(new RegExp(`--${token}\\s*:`))
    }
  })
  it('has no color value in a stylesheet', () => {
    for (const { file, text } of styles.filter((s) => s.file.endsWith('.css'))) {
      // `color-mix(in oklch, …)` names a color space and no value, so `oklch(` does not match it.
      expect(text, file).not.toMatch(/#(?:[0-9a-f]{3,4}){1,2}\b|\b(?:rgba?|hsla?|oklch)\(/i)
    }
  })
  it('has the accent of both themes in its favicon', () => {
    const favicon = read(`${name}/public/favicon.svg`)
    expect(favicon).toContain(tokens(':root').primary)
    expect(favicon).toContain(tokens('.dark').primary)
  })
})
