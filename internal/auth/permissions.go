package auth

// Manages indica si el usuario es admin de ese coworking.
func (u User) Manages(coworkingID int64) bool {
	return u.Role == RoleAdmin && u.CoworkingID != nil && *u.CoworkingID == coworkingID
}
