package index

import "testing"

type Product struct {
	ID    int
	Title string
}

func TestIndexUsers(t *testing.T) {
	users := []User{{"ada@example.com", "Ada"}, {"grace@example.com", "Grace"}}
	byEmail := IndexBy(users, func(u User) string { return u.Email })
	if byEmail["grace@example.com"].Name != "Grace" {
		t.Errorf("byEmail = %v, want grace@example.com to map to Grace", byEmail)
	}
}

func TestIndexProducts(t *testing.T) {
	products := []Product{{101, "Keyboard"}, {202, "Mouse"}}
	byID := IndexBy(products, func(p Product) int { return p.ID })
	if byID[202].Title != "Mouse" {
		t.Errorf("byID = %v, want 202 to map to Mouse", byID)
	}
}
