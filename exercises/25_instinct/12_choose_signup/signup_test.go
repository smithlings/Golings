package signup

import "testing"

func TestValidate(t *testing.T) {
	good := User{"Ada", "ada@example.com", "correct horse", 30}
	tests := []struct {
		name string
		mod  func(u *User)
		want string
	}{
		{"valid", func(u *User) {}, ""},
		{"age 13", func(u *User) { u.Age = 13 }, ""},
		{"age 12", func(u *User) { u.Age = 12 }, "age must be 13 or more"},
		{"no name", func(u *User) { u.Name = "" }, "name is required"},
		{"blank name", func(u *User) { u.Name = "   " }, "name is required"},
		{"bad email", func(u *User) { u.Email = "ada.example.com" }, "email must contain @"},
		{"short password", func(u *User) { u.Password = "1234567" }, "password must be at least 8 bytes"},
		{"password of 8", func(u *User) { u.Password = "12345678" }, ""},
		{"first problem wins", func(u *User) { u.Email, u.Age = "x", 3 }, "email must contain @"},
		{"order", func(u *User) { *u = User{} }, "name is required"},
	}
	for _, tt := range tests {
		u := good
		tt.mod(&u)
		err := Validate(u)
		switch {
		case tt.want == "" && err != nil:
			t.Errorf("%s: Validate(%+v) = %v, want nil", tt.name, u, err)
		case tt.want != "" && (err == nil || err.Error() != tt.want):
			t.Errorf("%s: Validate(%+v) = %v, want %q", tt.name, u, err, tt.want)
		}
	}
}
