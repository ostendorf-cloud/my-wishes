// SPDX-License-Identifier: Apache-2.0

/** Compare normalized scalar fields with the form as opened, even after a refetch. */
export function changedFields<T extends object>(initial: T, current: T): Partial<T> {
  const changes: Partial<T> = {}
  for (const key in current) {
    if (current[key] !== initial[key]) changes[key] = current[key]
  }
  return changes
}

export function quantityError(input: string, max: number): string | undefined {
  if (!input.trim()) return 'errors.field.required'
  const value = Number(input)
  if (!Number.isInteger(value)) return 'errors.field.invalid_format'
  if (value < 1 || value > max) return 'errors.field.out_of_range'
}
