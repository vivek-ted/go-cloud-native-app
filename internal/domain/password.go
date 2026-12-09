package domain

// PasswordHasher hashes passwords and checks them against stored hashes.
type PasswordHasher interface {
	Hash(password string) (string, error)
	// Compare reports whether password matches hash; err is only for malformed hashes or internal failures.
	Compare(hash, password string) (match bool, err error)
}
