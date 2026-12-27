// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { imageChange, imageUrl, missingFields, previewFields, replacesInput } from '../app/utils/preview'

const preview = (over: Partial<Schemas['WishPreview']> = {}): Schemas['WishPreview'] => ({
  unreadable: false,
  url: 'https://shop.example/p/1',
  title: 'Headphones',
  shop: 'Example Shop',
  price_cents: 12990,
  currency: 'EUR',
  image_id: null,
  ...over,
})

describe('previewFields', () => {
  it('maps every field of a full preview', () => {
    expect(previewFields(preview({ currency: 'CHF' }))).toEqual({
      title: 'Headphones',
      shop: 'Example Shop',
      url: 'https://shop.example/p/1',
      price: '129.90',
      currency: 'CHF',
    })
  })
  it('leaves out what the page did not name', () => {
    expect(previewFields(preview({ title: ' ', shop: '', price_cents: null, currency: null }))).toEqual({
      url: 'https://shop.example/p/1',
    })
  })
  it('keeps a price of zero cents', () => {
    expect(previewFields(preview({ price_cents: 5 })).price).toBe('0.05')
  })
  it('does not take a currency without a price', () => {
    expect(previewFields(preview({ price_cents: null, currency: 'USD' })).currency).toBeUndefined()
  })
})

describe('previewFields of an unreadable preview', () => {
  const unreadable = preview({ unreadable: true, title: 'Blue Desk Lamp', price_cents: null, currency: null })
  it('takes the title from the address for an empty title field', () => {
    expect(previewFields(unreadable, ' ').title).toBe('Blue Desk Lamp')
  })
  it('keeps a typed title', () => {
    expect(previewFields(unreadable, 'My lamp').title).toBeUndefined()
  })
  it('replaces a typed title with the one of a readable page', () => {
    expect(previewFields(preview(), 'My headphones').title).toBe('Headphones')
  })
})

describe('missingFields', () => {
  it('is empty when title, price and picture are there', () => {
    expect(missingFields(preview({ image_id: 'a1' }))).toEqual([])
  })
  it('names what the page left open, in the order of the form', () => {
    expect(missingFields(preview({ title: ' ', price_cents: null }))).toEqual(['title', 'price', 'picture'])
    expect(missingFields(preview())).toEqual(['picture'])
  })
})

describe('replacesInput', () => {
  const empty = { title: '', shop: '', url: '', price: '', currency: 'EUR' }
  const next = previewFields(preview())
  it('is false for an empty form', () => {
    expect(replacesInput(empty, next)).toBe(false)
  })
  it('is false when the typed value is the new value', () => {
    expect(replacesInput({ ...empty, title: 'Headphones ', price: '129.90' }, next)).toBe(false)
  })
  it('is true when a typed value differs', () => {
    expect(replacesInput({ ...empty, title: 'My own title' }, next)).toBe(true)
    expect(replacesInput({ ...empty, price: '99' }, next)).toBe(true)
  })
  it('ignores a field the preview does not fill', () => {
    expect(replacesInput({ ...empty, shop: 'Mine' }, { title: 'Headphones' })).toBe(false)
  })
  it('does not count the default currency', () => {
    expect(replacesInput({ ...empty, currency: 'EUR' }, { currency: 'CHF' })).toBe(false)
  })
})

describe('imageChange', () => {
  it.each([
    ['a1', 'a1', {}],
    [null, null, {}],
    [null, 'b2', { image_id: 'b2' }],
    ['a1', 'b2', { image_id: 'b2' }],
    ['a1', null, { clear_image: true }],
  ])('from %s to %s', (current, next, want) => {
    expect(imageChange(current, next)).toEqual(want)
  })
})

describe('imageUrl', () => {
  it('uses the host of the page without an API address', () => {
    expect(imageUrl('', 'https://app.example', 'abc')).toBe('https://app.example/api/images/abc')
  })
  it('uses the API address of the settings', () => {
    expect(imageUrl('https://api.example/', 'https://app.example', 'abc')).toBe(
      'https://api.example/api/images/abc',
    )
  })
  it('points a guest to the picture below the share token', () => {
    expect(imageUrl('', 'https://app.example', 'abc', 'tok')).toBe(
      'https://app.example/api/shared/tok/images/abc',
    )
  })
})
