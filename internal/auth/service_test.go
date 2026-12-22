package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// fakeRepository guarda los usuarios en memoria, indexados por id.
type fakeRepository struct{ users map[int64]User }

func (f *fakeRepository) Create(ctx context.Context, user User) (User, error) {
	if _, err := f.FindByEmail(ctx, user.Email); err == nil {
		return User{}, ErrEmailTaken
	}
	user.ID = int64(len(f.users) + 1)
	f.users[user.ID] = user
	return user, nil
}

func (f *fakeRepository) FindByEmail(_ context.Context, email string) (User, error) {
	for _, user := range f.users {
		if user.Email == email {
			return user, nil
		}
	}
	return User{}, ErrNotFound
}

func (f *fakeRepository) FindByID(_ context.Context, id int64) (User, error) {
	user, ok := f.users[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return user, nil
}

func newTestService() (*Service, *fakeRepository) {
	repository := &fakeRepository{users: map[int64]User{}}
	return NewService(repository, testHasher, NewTokens(testSecret, time.Now)), repository
}

func TestRegister(t *testing.T) {
	service, _ := newTestService()
	ctx := context.Background()

	session, err := service.Register(ctx, "  Ana  ", " Ana@Nidos.TEST ", "password1")
	if err != nil {
		t.Fatal(err)
	}
	user := session.User
	if user.Name != "Ana" || user.Email != "ana@nidos.test" || user.Role != RoleMember || session.Token == "" {
		t.Errorf("session = %+v", session)
	}

	tests := []struct {
		name, userName, email, password string
		want                            error
	}{
		{"same email", "Ana", "ANA@nidos.test", "password1", ErrEmailTaken},
		{"empty name", "   ", "a@nidos.test", "password1", ErrInvalidInput},
		{"long name", strings.Repeat("a", 51), "a@nidos.test", "password1", ErrInvalidInput},
		{"bad email", "Ana", "ana", "password1", ErrInvalidInput},
		{"email with name", "Ana", "Ana <b@nidos.test>", "password1", ErrInvalidInput},
		{"password of 7", "Ana", "a@nidos.test", "1234567", ErrInvalidInput},
		{"password of 21", "Ana", "a@nidos.test", strings.Repeat("a", 21), ErrInvalidInput},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := service.Register(ctx, test.userName, test.email, test.password)
			if !errors.Is(err, test.want) {
				t.Errorf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestLoginAndAuthenticate(t *testing.T) {
	service, repository := newTestService()
	ctx := context.Background()

	registered, err := service.Register(ctx, "Ana", "ana@nidos.test", "password1")
	if err != nil {
		t.Fatal(err)
	}

	login := func(email, password string, want error) {
		t.Helper()
		if _, err := service.Login(ctx, email, password); !errors.Is(err, want) {
			t.Errorf("Login(%q, %q) error = %v, want %v", email, password, err, want)
		}
	}
	login("ANA@nidos.test", "password1", nil)
	login("ana@nidos.test", "wrong-password", ErrInvalidCredentials)
	login("nobody@nidos.test", "password1", ErrInvalidCredentials)
	login("", "password1", ErrInvalidInput)

	user := repository.users[registered.User.ID]
	user.Status = StatusBlocked
	repository.users[user.ID] = user

	login("ana@nidos.test", "password1", ErrUserBlocked)
	// Con la contraseña incorrecta no se revela el bloqueo.
	login("ana@nidos.test", "wrong-password", ErrInvalidCredentials)

	if _, err := service.Authenticate(ctx, registered.Token); !errors.Is(err, ErrUserBlocked) {
		t.Errorf("Authenticate(blocked) error = %v, want %v", err, ErrUserBlocked)
	}
	delete(repository.users, user.ID)
	if _, err := service.Authenticate(ctx, registered.Token); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("Authenticate(deleted) error = %v, want %v", err, ErrInvalidToken)
	}
}
