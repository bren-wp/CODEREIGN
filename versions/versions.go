// Package versions exposes the immutable consultation draft bytes.
package versions

import _ "embed"

//go:embed MITCRL-1.0-draft-4/LICENSE
var draft string

const Draft3Identifier = "LicenseRef-MITCRL-1.0-draft-3"

const PreviousIdentifier = "LicenseRef-MITCRL-1.0-draft-2"

const LegacyIdentifier = "LicenseRef-MITCRL-1.0-draft"

const Identifier = "LicenseRef-MITCRL-1.0-draft-4"

// Draft returns the canonical non-operative license text.
func Draft() string { return draft }
