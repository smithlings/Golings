# Drill: interfaces

The runner asks these cases one at a time with `golings drill`, once this chapter is
finished. For each one decide whether it is fine, broken, or whether it depends on a
fact that is not given.

## 1. The weekly check

A technician checks a lift every week. `Check` must return nil if both parts are in
order. `test` comes from a package that you have not seen. It returns nil for a part
without a fault, and `*Fault` has an `Error` method.

```go
func Check(test func(part string) *Fault) error {
	for _, part := range []string{"door", "brake"} {
		if fault := test(part); fault != nil {
			return fault
		}
	}
	return nil
}
```

## 2. Was there frost?

A garden club notes the lowest temperature of each night in whole degrees. Members look
up a night before they plant. If nobody has measured in that night, they should read
"not measured".

```go
func Night(lowest map[string]int, date string) string {
	degrees := lowest[date]
	if degrees == 0 {
		return "not measured"
	}
	return fmt.Sprintf("%d degrees", degrees)
}
```

## 3. A lift that works

A company looks after lifts. `*Fault` has an `Error` method. `fault` returns nil if a
lift has no fault, and the report should then say that all is well.

```go
func (l Lift) fault() *Fault {
	if l.DoorStuck {
		return &Fault{Part: "door"}
	}
	return nil
}

func Report(l Lift) string {
	f := l.fault()
	if f == nil {
		return "all is well"
	}
	return fmt.Sprintf("please repair: %v", f)
}
```

## 4. The nightly test

Every night each lift tests itself, and lifts with a fault are stopped. `SelfTest` is in
a package that you have not seen. Its documentation says: "SelfTest returns nil if the
lift is in order, and otherwise a *Fault that says which part is broken." `*Fault` has
an `Error` method.

```go
func Inspect(lifts []Lift) []string {
	var stopped []string
	for _, lift := range lifts {
		var err error
		if err = lift.SelfTest(); err != nil {
			stopped = append(stopped, lift.Name)
		}
	}
	return stopped
}
```

## 5. A badge for the visitor

A chess club prints badges with the name in capital letters. The list of members on the
website shows the names exactly as the members typed them.

```go
type Member struct {
	ID, Rating int
	Name       string
}

func (c *Club) Member(id int) *Member {
	for i := range c.members {
		if c.members[i].ID == id {
			return &c.members[i]
		}
	}
	return nil
}

func Badge(c *Club, id int) string {
	m := c.Member(id)
	if m == nil {
		return ""
	}
	m.Name = strings.ToUpper(m.Name)
	return fmt.Sprintf("%s (%d)", m.Name, m.Rating)
}
```

## 6. Before the doors close

A lift may start when `Ready` returns nil. `*Fault` has an `Error` method.

```go
func Ready(doorOpen, tooHeavy bool) error {
	var fault *Fault
	if doorOpen {
		fault = &Fault{Part: "door"}
	}
	if tooHeavy {
		fault = &Fault{Part: "load"}
	}
	return fault
}
```
