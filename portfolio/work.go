// SPDX-License-Identifier: MIT

package portfolio

import "sync/atomic"

// work counts the steps the loops over the lines of business of a contract take, so that a test can prove that the work
// grows with the lines and not with their square, which a clock cannot do without flaking under load. It is only read
// by tests.
var work atomic.Int64

func tick(n int) { work.Add(int64(n)) }
