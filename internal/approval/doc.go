// Package approval keeps the approvals of config directories: what a person accepted, and a start compares against.
// It also reports which layers of the confinement this machine enforces, which an approval records.
//
// The store guards against the confined program only while Landlock keeps that program from writing it,
// and the terminal layer keeps it from typing into the caller's shell.
// Code that runs unconfined as the user can write the store as any other file of the user's.
//
// docs/config-directory.md specifies the store, and docs/running.md the layers.
package approval
