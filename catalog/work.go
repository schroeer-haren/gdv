// SPDX-License-Identifier: MIT

package catalog

import "sync/atomic"

// work counts the steps New takes, so that a test can prove that the work grows with the layouts and not with their
// square, which a clock cannot do without flaking under load. It is only read by tests.
var work atomic.Int64

func tick(n int) { work.Add(int64(n)) }
