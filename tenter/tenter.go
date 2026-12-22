// Package tenter checks a tenter policy and confines a process tree on Linux with Landlock.
// The policy is the caller's grants file; the package grants nothing of its own.
//
// It confines files, and TCP where asked to, and can serve the proxy on listeners its caller holds.
// The namespaces and mounts of a full start come from `tenter run` alone.
//
// The package is the module's public surface over the implementation under internal/:
// its types are aliases for the internal types,
// and its functions call the internal ones.
// docs/go-package.md groups its functions by task.
package tenter

// Version is tenter's version in semantic-version form, without a leading v.
// On main it is the next release's version with a -dev suffix;
// in the commit a release tag points at, it is that release's own version.
const Version = "0.18.0-dev"
