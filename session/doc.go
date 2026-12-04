// Package session provides cookie-backed sessions with pluggable stores.
//
// Oturum verisi JSON uyumlu değerlerden oluşur. Varsayılan bellek içi store
// geliştirme ve test içindir; SQLStore aynı sözleşmeyi database/sql üzerinden
// uygular. Yönetici yalnızca Load/Save/Destroy çağrılarında I/O yapar.
package session
