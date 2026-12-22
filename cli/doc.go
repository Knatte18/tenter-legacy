// Package cli holds the `tenter` command, which runs a program confined by Landlock, seccomp and Linux namespaces.
// [Command] answers it, for a binary to run or a Go host to mount among its own commands.
//
// Its verbs are:
//   - run, which starts a program under the grants file of a config directory;
//   - approve, which records a person's approval of a config directory, without which run refuses it;
//   - init, which writes a grants file from a template;
//   - freeze, which runs a command, such as host git, while the starts that could interfere with it are held;
//   - events, which prints a proxy events file readably.
//
// docs/running.md specifies run's command line, the layers and every verb's exit statuses.
// docs/config-directory.md specifies approve and init, docs/git-check.md freeze, and docs/network.md events.
// docs/overview.md describes a start's steps, and docs/go-package.md what a host that mounts the command must do.
package cli
