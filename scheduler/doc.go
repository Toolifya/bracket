// Package scheduler parses five-field cron expressions and runs compile-time
// registered tasks without reflection or third-party dependencies.
//
// Görevler uygulama paketinde //bracket:schedule ile işaretlenir; bracket
// generate bunları schedules_gen.go içindeki Schedules listesine bağlar.
package scheduler
