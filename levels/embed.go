package levels

import "embed"

// Files contains the level data used by native and browser builds.
//
//go:embed circus.json doughnut.json
var Files embed.FS
