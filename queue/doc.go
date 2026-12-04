// Package queue provides a small, typed job queue with file and SQL drivers.
//
// Jobs are identified by name and carry bytes; applications register handlers
// explicitly in a Worker. Kuyruk keşfi ve iş kaydı reflection kullanmaz.
package queue
