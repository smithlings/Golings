package lostbookings

import (
	"context"
	"database/sql"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const tables = `
	CREATE TABLE members (
		id     INTEGER PRIMARY KEY,
		name   TEXT NOT NULL,
		street TEXT NOT NULL,
		locker INTEGER
	);
	CREATE TABLE bookings (
		id        INTEGER PRIMARY KEY,
		member_id INTEGER NOT NULL REFERENCES members (id) ON DELETE CASCADE,
		court     INTEGER NOT NULL,
		day       TEXT NOT NULL,
		UNIQUE (court, day)
	);
	INSERT INTO members VALUES
		(88,  'Bo Lind',    '4 Mill Lane',   NULL),
		(97,  'Ines Rocha', '12 Park Road',  31),
		(118, 'Tom Baker',  '9 High Street', 7),
		(305, 'Ada Okafor', '1 Quay',        52);
	INSERT INTO bookings (member_id, court, day) VALUES
		(88,  1, '2026-03-11'),
		(97,  2, '2026-03-06'),
		(97,  2, '2026-03-13'),
		(305, 3, '2026-03-02'),
		(305, 3, '2026-03-09'),
		(305, 1, '2026-03-16');`

// everybody is the feed on a night on which nothing has changed.
const everybody = `[
	{"id": 88,  "name": "Bo Lind",    "street": "4 Mill Lane"},
	{"id": 97,  "name": "Ines Rocha", "street": "12 Park Road"},
	{"id": 118, "name": "Tom Baker",  "street": "9 High Street"},
	{"id": 305, "name": "Ada Okafor", "street": "1 Quay"}
]`

// person is one member with everything the hall knows. Locker 0 means none.
type person struct {
	Name, Street string
	Locker       int
	Bookings     []Booking
}

func before() map[int64]person {
	return map[int64]person{
		88:  {"Bo Lind", "4 Mill Lane", 0, []Booking{{1, "2026-03-11"}}},
		97:  {"Ines Rocha", "12 Park Road", 31, []Booking{{2, "2026-03-06"}, {2, "2026-03-13"}}},
		118: {"Tom Baker", "9 High Street", 7, nil},
		305: {"Ada Okafor", "1 Quay", 52, []Booking{{3, "2026-03-02"}, {3, "2026-03-09"}, {1, "2026-03-16"}}},
	}
}

func TestSomebodyMoves(t *testing.T) {
	h := newHall(t)
	h.sync(`"1 Quay"`, `"27 Hill Road"`, Result{Changed: []int64{305}})
	want := before()
	ada := want[305]
	ada.Street = "27 Hill Road"
	want[305] = ada
	h.check("Ada Okafor moved", want)
}

func TestSomebodyMovesAgain(t *testing.T) {
	h := newHall(t)
	h.sync(`"12 Park Road"`, `"3 Dock Street"`, Result{Changed: []int64{97}})
	h.sync(`"Ines Rocha", "street": "12 Park Road"`, `"Ines Baker", "street": "9 High Street"`, Result{Changed: []int64{97}})
	want := before()
	ines := want[97]
	ines.Name, ines.Street = "Ines Baker", "9 High Street"
	want[97] = ines
	h.check("Ines Rocha moved twice and changed her name", want)
}

func TestNothingChanges(t *testing.T) {
	h := newHall(t)
	h.sync("", "", Result{})
	h.check("nothing changed", before())
}

func TestSomebodyNew(t *testing.T) {
	h := newHall(t)
	h.sync("[", `[{"id": 431, "name": "Mia Novak", "street": "6 Mill Lane"},`, Result{New: []int64{431}})
	if err := h.store.AddBooking(t.Context(), 431, Booking{4, "2026-03-20"}); err != nil {
		t.Errorf("the new member 431 books a court: %v", err)
	}
	want := before()
	want[431] = person{"Mia Novak", "6 Mill Lane", 0, []Booking{{4, "2026-03-20"}}}
	h.check("Mia Novak is new", want)
}

func TestSomebodyLeaves(t *testing.T) {
	h := newHall(t)
	h.sync(`{"id": 97,  "name": "Ines Rocha", "street": "12 Park Road"},`, "", Result{Gone: []int64{97}})
	want := before()
	delete(want, 97)
	h.check("Ines Rocha left", want)
	if err := h.store.AddBooking(t.Context(), 88, Booking{2, "2026-03-13"}); err != nil {
		t.Errorf("Ines Rocha left, and nobody else can have her court on 13 March: %v", err)
	}
	if err := h.store.AddBooking(t.Context(), 97, Booking{4, "2026-03-20"}); err == nil {
		t.Error("Ines Rocha left, and AddBooking still books a court for her, want an error")
	}
}

func TestAllAtOnce(t *testing.T) {
	h := newHall(t)
	feed := `[
		{"id": 432, "name": "Lea Wolf",   "street": "2 Quay"},
		{"id": 305, "name": "Ada Okafor", "street": "27 Hill Road"},
		{"id": 431, "name": "Mia Novak",  "street": "6 Mill Lane"},
		{"id": 97,  "name": "Ines Rocha", "street": "3 Dock Street"},
		{"id": 118, "name": "Tom Baker",  "street": "9 High Street"}
	]`
	h.sync(everybody, feed, Result{New: []int64{431, 432}, Changed: []int64{97, 305}, Gone: []int64{88}})
	want := before()
	delete(want, 88)
	ada, ines := want[305], want[97]
	ada.Street, ines.Street = "27 Hill Road", "3 Dock Street"
	want[305], want[97] = ada, ines
	want[431] = person{"Mia Novak", "6 Mill Lane", 0, nil}
	want[432] = person{"Lea Wolf", "2 Quay", 0, nil}
	h.check("two members were new, two moved and one left", want)
}

func TestBadFeeds(t *testing.T) {
	for what, feed := range map[string]string{
		"was cut off":              strings.TrimSuffix(strings.Replace(everybody, "1 Quay", "27 Hill Road", 1), "]"),
		"was empty":                "",
		"had no members":           "[]",
		"had a member without id":  `[{"name": "Bo Lind", "street": "7 Quay"}]`,
		"was the page of an error": "<html>502 Bad Gateway</html>",
	} {
		h := newHall(t)
		if res, err := Sync(t.Context(), h.store, strings.NewReader(feed)); err == nil {
			t.Errorf("the feed %s, and Sync returned %+v and no error", what, res)
		}
		h.check("the feed "+what, before())
	}
}

func TestStopped(t *testing.T) {
	h := newHall(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	feed := strings.Replace(everybody, "1 Quay", "27 Hill Road", 1)
	if _, err := Sync(ctx, h.store, strings.NewReader(feed)); err == nil {
		t.Error("ctx had ended, and Sync returned no error")
	}
	h.check("ctx had ended", before())
}

// The mail that confirms a booking names its ID.
func TestBookingsKeepTheirIDs(t *testing.T) {
	h := newHall(t)
	h.sync(`"12 Park Road"`, `"3 Dock Street"`, Result{Changed: []int64{97}})
	var n int
	if err := h.db.QueryRow("SELECT count(*) FROM bookings WHERE member_id = 97 AND id IN (2, 3)").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("Ines Rocha moved, and %d of her bookings still have the IDs 2 and 3 from her mails, want both", n)
	}
}

// The database refuses one member in the middle of the night.
func TestStoreFails(t *testing.T) {
	const full = "BEGIN SELECT RAISE(ABORT, 'the disk is full'); END;"
	for what, trigger := range map[string]string{
		"adding member 431":  "CREATE TRIGGER a BEFORE INSERT ON members WHEN NEW.id = 431 " + full,
		"writing member 305": "CREATE TRIGGER a BEFORE UPDATE ON members WHEN NEW.id = 305 " + full + "CREATE TRIGGER b BEFORE INSERT ON members WHEN NEW.id = 305 " + full,
		"deleting member 88": "CREATE TRIGGER a BEFORE DELETE ON members WHEN OLD.id = 88 " + full,
	} {
		h := newHall(t)
		if _, err := h.db.Exec(trigger); err != nil {
			t.Fatal(err)
		}
		feed := `[
			{"id": 97,  "name": "Ines Rocha", "street": "3 Dock Street"},
			{"id": 118, "name": "Tom Baker",  "street": "9 High Street"},
			{"id": 431, "name": "Mia Novak",  "street": "6 Mill Lane"},
			{"id": 305, "name": "Ada Okafor", "street": "27 Hill Road"}
		]`
		if res, err := Sync(t.Context(), h.store, strings.NewReader(feed)); err == nil {
			t.Errorf("%s failed, and Sync returned %+v and no error", what, res)
		}
		h.check(what+" failed", before())
	}
}

// ownLock is set when Sync, alone with the database, waits for a lock. Only Sync can hold it,
// and each of the other tests would wait for it for five seconds.
var ownLock bool

type hall struct {
	t     *testing.T
	store *Store
	db    *sql.DB // a connection of the test's own
}

func newHall(t *testing.T) *hall {
	t.Helper()
	if ownLock {
		t.Skip("Sync waits for itself, see the first failure")
	}
	path := filepath.Join(t.TempDir(), "hall.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(tables); err != nil {
		t.Fatal(err)
	}
	store, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return &hall{t, store, db}
}

// sync runs a night with the usual feed, in which one text is replaced.
func (h *hall) sync(old, new string, want Result) {
	h.t.Helper()
	feed := strings.Replace(everybody, old, new, 1)
	got, err := Sync(h.t.Context(), h.store, strings.NewReader(feed))
	if err != nil && strings.Contains(err.Error(), "database is locked") {
		ownLock = true
		h.t.Fatalf("Sync: %v. Nobody else is using the database, so Sync waits for itself. Does a statement go through s.db while the transaction is open? The other tests are left out until this one passes", err)
	}
	if err != nil {
		h.t.Fatalf("Sync: %v", err)
	}
	if !same(got.New, want.New) || !same(got.Changed, want.Changed) || !same(got.Gone, want.Gone) {
		h.t.Errorf("Sync returned %+v, want %+v", got, want)
	}
}

func same(a, b []int64) bool {
	return len(a) == 0 && len(b) == 0 || reflect.DeepEqual(a, b)
}

// check compares everything the hall knows after a night with want.
func (h *hall) check(what string, want map[int64]person) {
	h.t.Helper()
	rows, err := h.db.Query("SELECT id, name, street, coalesce(locker, 0) FROM members")
	if err != nil {
		h.t.Fatal(err)
	}
	defer rows.Close()
	got := map[int64]person{}
	for rows.Next() {
		var id int64
		var p person
		if err := rows.Scan(&id, &p.Name, &p.Street, &p.Locker); err != nil {
			h.t.Fatal(err)
		}
		got[id] = p
	}
	if err := rows.Err(); err != nil {
		h.t.Fatal(err)
	}
	for id, w := range want {
		g, ok := got[id]
		if !ok {
			h.t.Errorf("%s, and member %d (%s) is no longer in the table members", what, id, w.Name)
			continue
		}
		if g.Name != w.Name || g.Street != w.Street {
			h.t.Errorf("%s, and member %d is %s, %s, want %s, %s", what, id, g.Name, g.Street, w.Name, w.Street)
		}
		if g.Locker != w.Locker {
			h.t.Errorf("%s, and member %d (%s) has locker %d, want %d (0 means none)", what, id, w.Name, g.Locker, w.Locker)
		}
		bookings, err := h.store.Bookings(h.t.Context(), id)
		if err != nil {
			h.t.Fatalf("Bookings(%d): %v", id, err)
		}
		if len(bookings)+len(w.Bookings) > 0 && !reflect.DeepEqual(bookings, w.Bookings) {
			h.t.Errorf("%s, and member %d (%s) has the bookings %v, want %v", what, id, w.Name, bookings, w.Bookings)
		}
	}
	for id, g := range got {
		if _, ok := want[id]; !ok {
			h.t.Errorf("%s, and member %d (%s) is in the table members, want no such row", what, id, g.Name)
		}
	}
	var orphans int
	if err := h.db.QueryRow("SELECT count(*) FROM bookings WHERE member_id NOT IN (SELECT id FROM members)").Scan(&orphans); err != nil {
		h.t.Fatal(err)
	}
	if orphans > 0 {
		h.t.Errorf("%s, and %d booking(s) belong to a member who does not exist", what, orphans)
	}
}
