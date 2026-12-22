// Package grants loads the caller's grants file, the one source of what a restriction allows.
// It resolves the file's grants, read-only paths, private places and git_check trees on this machine.
// From them it builds the Landlock rules, the mount plans and the environment of a start.
// It refuses a grant that reaches what tenter itself relies on, such as the approval store or a credential file.
//
// docs/grants-file.md specifies the file and its refusals, and docs/network.md its network section.
package grants
