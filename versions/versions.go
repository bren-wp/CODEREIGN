// Package versions exposes the immutable consultation draft bytes.
package versions

import _ "embed"

//go:embed MITCRL-1.0-draft/LICENSE
var draft string

const Identifier = "LicenseRef-MITCRL-1.0-draft"

// Draft returns the canonical non-operative license text.
func Draft() string { return draft }
