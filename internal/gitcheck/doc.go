// Package gitcheck finds what a confined program changed in the git places of a start's git_check trees.
// Such a change could make host git run code of the program's.
//
// A git place is a .git entry of any type or a bare layout.
// A redirect path is a file or directory through which a git directory leads git to config, hooks or another directory.
// The package records both before the program starts, judges each change while it runs, and compares again at the end.
// It records a git place or redirect path only where the start can write it.
// A config, index or hook directory it cannot read fails the record wherever it lies.
//
// The package runs no git, and leaves the renaming of what it finds to a function its caller gives.
// docs/git-check.md specifies what is recorded, refused and renamed.
package gitcheck
