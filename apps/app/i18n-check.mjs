// SPDX-License-Identifier: Apache-2.0

import { errorCodes, fieldErrorCodes } from '@my-wishes/api-client/enums'

export default {
  appName: 'My Wishes',
  products: { 'My Wishes': ['Wishlist'] }, // name-ok: detect the former product spelling
  families: [
    { prefix: 'errors.code', values: errorCodes, extra: ['unknown'] },
    { prefix: 'errors.field', values: fieldErrorCodes, extra: ['unknown'] },
  ],
}
