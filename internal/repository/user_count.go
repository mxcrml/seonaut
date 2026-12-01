package repository

// Astralrank: used by the signup policy (see internal/services/signup_policy.go).

// CountUsers returns the number of user accounts stored in the database,
// including disabled ones.
func (ds *UserRepository) CountUsers() (int, error) {
	var count int
	err := ds.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)

	return count, err
}
