// SPDX-License-Identifier: Apache-2.0

/** Compare normalized scalar fields with the form as opened, even after a refetch. */
export function changedFields<T extends object>(initial: T, current: T): Partial<T> {
  const changes: Partial<T> = {}
  for (const key in current) {
    if (current[key] !== initial[key]) changes[key] = current[key]
  }
  return changes
}
