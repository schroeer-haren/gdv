// SPDX-License-Identifier: MIT

package catalog

import "errors"

var (
	// ErrNoField means the layout has no such field. For a call with a literal
	// name or position this is a programming error.
	ErrNoField = errors.New("catalog: layout has no such field")
	// ErrAmbiguous means several fields of the layout have the name.
	ErrAmbiguous = errors.New("catalog: several fields have this name")
	// ErrFormat means the file is not a catalog file this version can read: not
	// gzip, not JSON, or a format number it does not know.
	ErrFormat = errors.New("catalog: unsupported catalog file")
	// ErrFileTooLarge means the catalog file is larger than MaxFileSize once unpacked.
	ErrFileTooLarge = errors.New("catalog: catalog file too large")
)
