// Package event provides a typed, concurrency-safe event dispatcher.
//
// Events and listeners are declared with //bracket:event and
// //bracket:listener. The Bracket generator emits a package-specific Events
// type in events_gen.go; this package is the runtime used by that code.
package event
