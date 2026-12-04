// Package auth provides standard-library password hashing, a minimal user
// identity and generated authorization policies.
//
// Parolalar PBKDF2-HMAC-SHA256 ile tuzlanır; karşılaştırma sabit zamanlıdır.
// Politikalar uygulama paketinde //bracket:policy ile işaretlenir ve bracket
// generate tarafından policies_gen.go içinde derleme zamanına taşınır.
// SignToken/VerifyToken ve SignURL/VerifyURL HMAC-SHA256 ile süreli token ve
// medya URL'leri üretir.
package auth
