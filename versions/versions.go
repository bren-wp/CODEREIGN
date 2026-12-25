// Package versions exposes the immutable consultation draft bytes.
package versions

import _ "embed"

//go:embed MITCRL-1.0-draft-3/LICENSE
var draft string

const PreviousIdentifier = "LicenseRef-MITCRL-1.0-draft-2"

const LegacyIdentifier = "LicenseRef-MITCRL-1.0-draft"

const Identifier = "LicenseRef-MITCRL-1.0-draft-3"

// Draft returns the canonical non-operative license text.
func Draft() string { return draft }
