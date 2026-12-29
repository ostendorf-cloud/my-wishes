// SPDX-License-Identifier: Apache-2.0

// docs-links: no broken internal link or anchor. It runs the report of duxt, which checks every
// link the way the theme resolves it, and fails on every error and on every warning. A warning
// of duxt is a broken link, a page without a title or description, or a generated section that
// could not be read. Run it from apps/docs after a build: node scripts/check-links.ts
import { execFileSync } from 'node:child_process'
import { readdir, readFile } from 'node:fs/promises'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { brotliDecompressSync, gunzipSync } from 'node:zlib'
import { siteLocales, siteUrl } from '../site.ts'

interface Report {
  pages?: unknown[]
  findings: { errors: string[]; warnings: string[] }
}

// The command of the layer, which the package manager links into the app as a direct dependency.
const bin = fileURLToPath(new URL('../node_modules/@kirchdev/duxt/bin/duxt.mjs', import.meta.url))

let output: string
try {
  output = execFileSync(process.execPath, [bin, 'report', '--json'], {
    encoding: 'utf8',
    maxBuffer: 64 << 20,
  })
} catch (error) {
  // The report exits with 1 when the documentation has errors, and still prints them.
  output = (error as { stdout?: string }).stdout ?? ''
  if (!output) throw error
}

const report = JSON.parse(output) as Report
const problems = [...report.findings.errors, ...report.findings.warnings]

if (!report.pages || report.pages.length === 0) {
  console.error('docs-links: the report has no pages. Build the site first: task build:docs')
  process.exit(1)
}
if (problems.length > 0) {
  for (const problem of problems) console.error(`docs-links: ${problem}`)
  process.exit(1)
}
console.log(`docs-links: ${report.pages.length} pages, no broken link, no missing title or description`)

// Duxt's report checks content links. The redirect pages only exist in the static export.
const firstPages = {
  'getting-started': 'what-is-my-wishes',
  guides: 'fill-a-wish-from-a-shop-link',
  concepts: 'the-owner-never-sees-what-guests-took',
  reference: 'docs-image',
}
const sections = new Map<string, string>()
for (const locale of ['', ...siteLocales]) {
  for (const [section, first] of Object.entries(firstPages)) {
    const folder = locale ? `${locale}/${section}` : section
    sections.set(`${folder}/index.html`, `/${locale || siteLocales[0]}/${section}/${first}`)
  }
}

const root = '.output/public'
const files = new Set(await readdir(root, { recursive: true }))
const base = (process.env.NUXT_APP_BASE_URL ?? '').replace(/\/+$/, '')
const underBase = (path: string) => path === base || path.startsWith(base + '/')

for (const file of files) {
  if (!file.endsWith('.html')) continue
  const bytes = await readFile(join(root, file))
  const html = bytes.toString()
  const refreshes = [
    ...html.matchAll(/<meta\b[^>]*http-equiv=["']refresh["'][^>]*content=["']\d+;\s*url=([^"']*)/gi),
  ]
  const scripts = [...html.matchAll(/<script\b[^>]*>\s*location\.replace\(\s*["']([^"']*)/g)]
  const expected = sections.get(file)
  if (expected) {
    sections.delete(file)
    if (!refreshes.length || !scripts.length) problems.push(`${file} needs both redirects to ${expected}`)
  }
  if (!refreshes.length && !scripts.length) continue

  const source = new URL(`${base}/${file.replace(/index\.html$/, '')}`, siteUrl)
  for (const [, target] of [...refreshes, ...scripts]) {
    const url = URL.parse(target, source)
    if (!target || !url || url.origin !== source.origin || !underBase(url.pathname)) {
      problems.push(`${file} redirects outside ${base}/ to "${target}"`)
      continue
    }
    const path = url.pathname.slice(base.length).replace(/\/$/, '')
    if (base && underBase(path)) problems.push(`${file} repeats ${base} in ${target}`)
    if (expected && path !== expected)
      problems.push(`${file} redirects to ${target}, expected ${base}${expected}`)
    const page = path.slice(1)
    if (!files.has(page + '/index.html') && !files.has(page.endsWith('.html') ? page : page + '.html')) {
      problems.push(`${file} redirects to missing page ${target}`)
    }
  }

  for (const [suffix, decode] of [
    ['.gz', gunzipSync],
    ['.br', brotliDecompressSync],
  ] as const) {
    const copy = file + suffix
    if (!files.has(copy)) continue
    try {
      if (!decode(await readFile(join(root, copy))).equals(bytes))
        problems.push(`${copy} differs from ${file}`)
    } catch (error) {
      problems.push(`cannot read ${copy} for ${file}: ${error}`)
    }
  }
}
for (const [file, target] of sections) problems.push(`missing ${file} redirect to ${base}${target}`)
if (problems.length) {
  for (const problem of problems) console.error(`docs-links: ${problem}`)
  process.exit(1)
}
console.log('docs-links: all exported redirects lead to existing pages under the base path')
