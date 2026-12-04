package auth

// User is the authenticated identity passed to policies. Uygulamalar kullanıcı
// kayıtlarını kendi depolama katmanında tutar; auth yalnızca politika
// kontrollerinin ihtiyaç duyduğu kimlik görünümünü taşır.
type User struct {
	ID     string
	Roles  []string
	Claims map[string]string
}

// HasRole reports whether u carries role. Nil receiver has no roles.
func (u *User) HasRole(role string) bool {
	if u == nil {
		return false
	}
	for _, candidate := range u.Roles {
		if candidate == role {
			return true
		}
	}
	return false
}

// Claim returns a claim value, or an empty string when it is absent.
func (u *User) Claim(key string) string {
	if u == nil {
		return ""
	}
	return u.Claims[key]
}
