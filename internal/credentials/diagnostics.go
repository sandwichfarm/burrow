package credentials

// Diagnostics is returned alongside Store from SelectStoreWithDiagnostics.
// Callers use this to surface user-facing warnings when the credential
// store selection auto-fell-back to plaintext file storage.
type Diagnostics struct {
	// AutoFellBackToFile is true when the OS-default selection path
	// dropped through to FileStore because no native store was available
	// (or, on darwin, because IsCI(env) suppressed Keychain selection).
	// It is FALSE when the user explicitly set BURROW_CREDENTIAL_STORE=file
	// (that's a deliberate choice, not a fallback).
	AutoFellBackToFile bool

	// Reason is a short human-readable explanation suitable for warning text.
	// Example: "no native credential store available on linux"
	// Example: "skipping macOS Keychain in CI environment (CI=true)"
	Reason string
}
