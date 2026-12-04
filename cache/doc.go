// Package cache stores byte values behind a small Store interface.
//
// Bellek store'u geliştirme ve test içindir; SQLStore aynı sözleşmeyi
// database/sql üzerinden uygular. Değerler store sınırında kopyalanır.
package cache
