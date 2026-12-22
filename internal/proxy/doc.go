// Package proxy is the proxy through which a program under network.access proxy reaches the network.
// It tunnels CONNECT requests to vetted public addresses, and decrypts nothing of them.
// It forwards plain-HTTP requests on trusted routes over TLS.
// A route's request carries the caller's credential, which the program never holds.
// A route may instead, or besides, forward the program's own Authorization.
// It counts what the program sends to untrusted hosts against upload budgets, and records its traffic as events.
//
// Its resolver, dialer, interface list and TLS roots are replaceable, so a test reaches no outside host.
//
// docs/network.md specifies the routes, the budgets and the events.
package proxy
