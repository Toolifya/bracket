// Package console runs compile-time registered command-line commands.
//
// Komutlar uygulama paketinde //bracket:command ile işaretlenir; bracket
// generate bunları commands_gen.go içindeki Commands listesine bağlar. Çalışma
// zamanında reflection veya dosya sistemi taraması yapılmaz.
package console
