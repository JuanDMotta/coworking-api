package auth

import "testing"

func TestManages(t *testing.T) {
	coworkingID := int64(1)
	admin := User{Role: RoleAdmin, CoworkingID: &coworkingID}

	for name, test := range map[string]struct {
		user User
		id   int64
		want bool
	}{
		"own coworking":           {admin, 1, true},
		"other coworking":         {admin, 2, false},
		"member":                  {User{Role: RoleMember}, 1, false},
		"admin without coworking": {User{Role: RoleAdmin}, 1, false},
	} {
		if got := test.user.Manages(test.id); got != test.want {
			t.Errorf("%s: Manages() = %v, want %v", name, got, test.want)
		}
	}
}
