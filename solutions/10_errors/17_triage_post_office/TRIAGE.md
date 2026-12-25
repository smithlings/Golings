# Triage: the post office

Ten pieces of code from the program of a post office, all about something that can go
wrong. For each one decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for input that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Some of these are fine, and some of the fine ones look wrong. Give yourself about
a minute each and do not run the code. Write the verdict, then why, then how sure
you are, from 50% (a coin toss) to 100%. The percent sign locks your answer, and
the runner explains that case before you go on to the next.

## 1. The list of post codes

At the start the program reads the file with the post codes, once. The caller gets the
error of `ReadAll`.

```go
func Codes(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	return string(data), err
}
```

Verdict: fine
Why: the file is only read, so a failing Close loses nothing
Sure: 80%

## 2. Too heavy for a letter

The counter calls `Check` when somebody hands in a letter. For a letter that is too heavy
it wants to offer a parcel, and it finds out with `errors.Is(err, ErrTooHeavy())`.

```go
func ErrTooHeavy() error {
	return errors.New("too heavy for a letter")
}

func Check(grams int) error {
	if grams > 1000 {
		return fmt.Errorf("letter of %d g: %w", grams, ErrTooHeavy())
	}
	return nil
}
```

Verdict: broken
Why: every call makes a new error, and errors.Is does not compare the text
Sure: 85%

## 3. A parcel for abroad

Before a parcel goes abroad, the clerk has to see everything that is wrong with it, in one
message. When nothing is wrong, `Ready` must return nil.

```go
func Ready(address, content string, cents int) error {
	var errs []error
	if address == "" {
		errs = append(errs, errors.New("the address is missing"))
	}
	if content == "" {
		errs = append(errs, errors.New("say what is in it"))
	}
	if cents < 0 {
		errs = append(errs, errors.New("the value is below 0"))
	}
	return errors.Join(errs...)
}
```

Verdict: fine
Why: without any errors Join returns nil, so a good parcel passes
Sure: 80%

## 4. The scales are silent

The scales at the counter are connected by a cable. When it is loose, `read` returns an
error. The label with the price is printed at once. The clerk sees only the price, and
cannot change the weight.

```go
func Weight(read func() (grams int, err error)) int {
	grams, err := read()
	if err != nil {
		log.Printf("scales: %v, going on with 1000 g", err)
		return 1000
	}
	return grams
}
```

Verdict: broken
Why: nobody at the counter learns that the weight was made up
Sure: 80%

## 5. The size of a letter

The rules for the sizes are written in the code of the program, and nowhere else.
`ParseSize` returns an error for text such as "235".

```go
var Standard = MustSize("235x125")

func MustSize(s string) Size {
	size, err := ParseSize(s)
	if err != nil {
		panic(err)
	}
	return size
}
```

Verdict: fine
Why: the text stands in the code, so a mistake shows at the first start
Sure: 80%

## 6. How much too long?

A parcel may be 120 cm long. When one is longer, the screen at the counter shows by how
much. `errors.As` looks in err for an error that has the type of `long`, and copies it
there.

```go
type TooLong struct{ Cm int }

func (e TooLong) Error() string {
	return fmt.Sprintf("%d cm too long", e.Cm)
}

func Accept(cm int) error {
	if cm > 120 {
		return &TooLong{Cm: cm - 120}
	}
	return nil
}

func Over(err error) int {
	var long TooLong
	if errors.As(err, &long) {
		return long.Cm
	}
	return 0
}
```

Verdict: broken
Why: Accept returns *TooLong and Over looks for TooLong, which is another type
Sure: 75%

## 7. The day report

In the evening the program writes the numbers of the day into a file. The caller shows the
error to the clerk, who then writes the report again. `w` is the open file.

```go
func Report(w io.WriteCloser, lines []string) (err error) {
	defer func() { err = w.Close() }()

	for _, line := range lines {
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return nil
}
```

Verdict: broken
Why: a Close that works puts nil over the error of the line
Sure: 85%

## 8. Streets without delivery

Every morning another program writes a file with the streets that are closed, one street
on each line, and the vans do not drive there. `Closed` reads it.

```go
func Closed(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("closed streets: %w", err)
	}
	lineBreak := func(r rune) bool { return r == '\n' }
	return strings.FieldsFunc(string(data), lineBreak), nil
}
```

Verdict: depends
Why: is there a file on days without closed streets?
Sure: 80%

## 9. Which counter is it?

Customers type a post code on the website, and it shows them the nearest post office.
`offices` has one for each of the 200 areas, and the first three digits name the area.

```go
func Nearest(offices map[string]string, code string) string {
	if len(code) != 5 {
		panic("bad post code: " + code)
	}
	office, ok := offices[code[:3]]
	if !ok {
		panic("no office for " + code)
	}
	return office
}
```

Verdict: broken
Why: a typing error of a customer is normal, and here it stops the program
Sure: 90%

## 10. The van is not there

The driver opens the plan for the day. When that fails, the screen shows the error. A
colleague says that every error needs some words of our own in front.

```go
func OpenPlan(path string) (*os.File, error) {
	return os.Open(path)
}
```

Verdict: fine
Why: the error of os.Open already has the name of the file in it
Sure: 75%

## Next time
