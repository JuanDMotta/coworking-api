package auth

import "testing"

// Un coste bajo basta para probar el comportamiento y es mucho más rápido.
var testHasher = PasswordHasher{Iterations: 1000}

func TestPasswordHasher(t *testing.T) {
	first, err := testHasher.Hash("secret-password")
	if err != nil {
		t.Fatal(err)
	}
	second, err := testHasher.Hash("secret-password")
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Error("two hashes of the same password are equal: the salt is not random")
	}

	tests := []struct {
		name     string
		password string
		hash     string
		want     bool
	}{
		{"correct", "secret-password", first, true},
		{"wrong password", "other-password", first, false},
		{"dummy hash", "secret-password", testHasher.dummyHash(), false},
		{"malformed hash", "secret-password", "not-a-hash", false},
	}
	for _, test := range tests {
		if got := testHasher.Verify(test.password, test.hash); got != test.want {
			t.Errorf("%s: Verify() = %v, want %v", test.name, got, test.want)
		}
	}
}
