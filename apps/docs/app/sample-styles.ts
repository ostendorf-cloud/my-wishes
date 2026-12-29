// SPDX-License-Identifier: Apache-2.0

import { transformerStyleToClass } from '@shikijs/transformers'

// Shiki collects the theme declarations, never the text of the request. Keep earlier classes
// for other code blocks and for the previous sample while it fades out.
const classes = transformerStyleToClass()
const sheet = new CSSStyleSheet()
document.adoptedStyleSheets.push(sheet)
let size = 0

export const sampleStyles = [
  classes,
  {
    postprocess() {
      const count = classes.getClassRegistry().size
      if (count === size) return
      sheet.replaceSync(classes.getCSS())
      size = count
    },
  },
]
