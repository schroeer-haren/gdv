// SPDX-License-Identifier: MIT

package check

import "sync/atomic"

// work counts the steps the loops over the records of a package take, so that a test can prove that the work
// grows with the records and not with their square, which a clock cannot do without flaking. It is only read
// by tests.
var work atomic.Int64

func tick(n int) { work.Add(int64(n)) }
