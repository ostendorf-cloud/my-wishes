// SPDX-License-Identifier: Apache-2.0
import { apiBase } from '@my-wishes/api-client'

import { centsToInput } from './money'

/** The fields of the wish form that a preview can fill. */
export interface FillFields {
  title: string
  shop: string
  url: string
  price: string
  currency: string
}

/**
 * What a preview says, as the values of the form fields. A field that the page did not name is left
 * out, so filling never empties a field. The currency follows the price. The title of an unreadable
 * preview is a guess from the address, so it only fills an empty title field.
 */
export function previewFields(
  preview: Schemas['WishPreview'],
  typedTitle = '',
  locale = 'en-US',
): Partial<FillFields> {
  const fields: Partial<FillFields> = {}
  const guess = preview.unreadable && typedTitle.trim() !== ''
  if (preview.title.trim() && !guess) fields.title = preview.title.trim()
  if (preview.shop.trim()) fields.shop = preview.shop.trim()
  if (preview.url.trim()) fields.url = preview.url.trim()
  if (preview.price_cents !== null) {
    fields.price = centsToInput(preview.price_cents, locale)
    if (preview.currency !== null) fields.currency = preview.currency
  }
  return fields
}

/** A field of the form that a readable page can leave open. */
export type MissingField = 'title' | 'price' | 'picture'

/** What the preview does not name among title, price and picture, in the order of the form. */
export function missingFields(preview: Schemas['WishPreview']): MissingField[] {
  const missing: MissingField[] = []
  if (!preview.title.trim()) missing.push('title')
  if (preview.price_cents === null) missing.push('price')
  if (preview.image_id === null) missing.push('picture')
  return missing
}

/**
 * Whether filling would replace something the person typed: a field with text whose value differs from
 * the new one. The currency does not count, because the form starts with a default.
 */
export function replacesInput(current: FillFields, next: Partial<FillFields>): boolean {
  return (['title', 'shop', 'url', 'price'] as const).some((key) => {
    const value = next[key]
    const typed = current[key].trim()
    return value !== undefined && typed !== '' && typed !== value
  })
}

/** The part of an update body that moves a wish from one picture to another. */
export function imageChange(
  current: string | null,
  next: string | null,
): { image_id: string } | { clear_image: true } | Record<string, never> {
  if (next === current) return {}
  return next === null ? { clear_image: true } : { image_id: next }
}

/** The address of a picture of the owner. An empty `apiUrl` is the host of the page. */
export function imageUrl(apiUrl: string, origin: string, id: string, token?: string): string {
  const base = apiBase(apiUrl, origin)
  return token === undefined
    ? `${base}/images/${encodeURIComponent(id)}`
    : `${base}/shared/${encodeURIComponent(token)}/images/${encodeURIComponent(id)}`
}
