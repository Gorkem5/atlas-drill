// Package maps carries the sample world files inside the binary.
package maps

import "embed"

//go:embed *.map
var FS embed.FS
