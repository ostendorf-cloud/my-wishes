// SPDX-License-Identifier: Apache-2.0

package picture

import "time"

// HoldTurn takes the turn as a picture that is being turned does, and returns how to give it back.
func HoldTurn() func() {
	turning <- struct{}{}
	return func() { <-turning }
}

// SetTurnWait changes how long a picture waits for its turn, and returns how to undo that.
func SetTurnWait(d time.Duration) func() {
	old := turnWait
	turnWait = d
	return func() { turnWait = old }
}
