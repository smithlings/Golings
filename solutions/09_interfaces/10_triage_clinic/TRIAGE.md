# Triage: the clinic

Ten pieces of code from the program of a small clinic. For each one decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for input that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Some of these are fine, and some of the fine ones look wrong. Give yourself about
a minute each and do not run the code. Write the verdict, then why, then how sure
you are, from 50% (a coin toss) to 100%. The percent sign locks your answer, and
the runner explains that case before you go on to the next.

## 1. Counting the visits of a day

The day report starts with `tally := Tally{}`, calls `CountVisits(kinds, tally)`
and then prints the numbers it finds in `tally`.

```go
type Counter interface {
	Count(kind string)
}

type Tally map[string]int

func (t Tally) Count(kind string) {
	t[kind]++
}

func CountVisits(kinds []string, c Counter) {
	for _, kind := range kinds {
		c.Count(kind)
	}
}
```

Verdict: fine
Why: the receiver is a copy of the map value, which refers to the same data
Sure: 90%

## 2. The blood pressure monitor

`io.Copy(recorder, monitor)` passes on what the monitor sends. It reads into one
buffer, over and over, and calls `Write` with the filled part each time. One call
holds one reading. In the evening the doctor looks at `Readings`.

```go
type Recorder struct {
	Readings [][]byte
}

func (r *Recorder) Write(p []byte) (int, error) {
	r.Readings = append(r.Readings, p)
	return len(p), nil
}
```

Verdict: broken
Why: every reading kept is a window on the one buffer that is reused
Sure: 90%

## 3. Patients from the old program

The old program exported a text file with one line per patient: the name, a tab and
all the notes since the first visit. Some patients have come here for thirty years.
The new program needs every name, or an error.

```go
func ReadNames(r io.Reader) ([]string, error) {
	var names []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		name, _, found := strings.Cut(scanner.Text(), "\t")
		if !found {
			return nil, fmt.Errorf("line %d: no tab", len(names)+1)
		}
		names = append(names, name)
	}
	return names, nil
}
```

Verdict: broken
Why: Scan also stops on an error, and nobody asks scanner.Err
Sure: 90%

## 4. What a visit costs

The bill adds up the fees of all visits, in cents. A checkup costs 40.00. A
vaccination costs 15.00 and the price of the vaccine. Visits are stored as values,
not as pointers.

```go
type Visit interface {
	Patient() string
}

func Fee(visit Visit) int {
	switch v := visit.(type) {
	case Checkup:
		return 4000
	case Vaccination:
		return 1500 + v.VaccineCents
	}
	return 0
}
```

Verdict: depends
Why: is there another kind of visit, and is it free?
Sure: 90%

## 5. Reminders by text message

`Gateway` is a struct with the address of the message service, and its `Send`
method, on `*Gateway`, reads that address. In the training room no message may go
out: the program calls `NewReminders(nil)` there, and `Remind` should do nothing.

```go
type Sender interface {
	Send(phone, text string) error
}

type Reminders struct {
	sender Sender
}

func NewReminders(gateway *Gateway) *Reminders {
	return &Reminders{sender: gateway}
}

func (r *Reminders) Remind(phone string) error {
	if r.sender == nil {
		return nil
	}
	return r.sender.Send(phone, "See you tomorrow!")
}
```

Verdict: broken
Why: sender holds the type *Gateway with a nil inside, so it is not nil
Sure: 90%

## 6. Results from the laboratory

The laboratory sends a file with one JSON object after another. The program opens
it with `os.Open` and passes it in. A file that was cut off in the middle of a
result must give an error.

```go
func ReadResults(r io.Reader) ([]Result, error) {
	var results []Result
	dec := json.NewDecoder(r)
	for {
		var result Result
		err := dec.Decode(&result)
		if err == io.EOF {
			return results, nil
		}
		if err != nil {
			return nil, fmt.Errorf("result %d: %w", len(results)+1, err)
		}
		results = append(results, result)
	}
}
```

Verdict: fine
Why: Decode returns the bare io.EOF, and only at a clean end
Sure: 90%

## 7. The doctor is late

The day's calendar is an `[]Entry` that holds `Appointment` and `Break` values.
`Start` is in minutes after midnight. When the doctor is late, every appointment in
the caller's calendar moves and the breaks stay.

```go
func Postpone(calendar []Entry, minutes int) {
	for _, entry := range calendar {
		if a, ok := entry.(Appointment); ok {
			a.Start += minutes
		}
	}
}
```

Verdict: broken
Why: the assertion hands out a copy, and the calendar keeps the old one
Sure: 90%

## 8. The scales in the hallway

`io.Copy(recorder, scales)` passes on what the scales send. It reads into one buffer,
over and over, and calls `Write` with the filled part each time. One call holds one
weight. At noon the nurse looks at `Readings`.

```go
type Recorder struct {
	Readings []string
}

func (r *Recorder) Write(p []byte) (int, error) {
	r.Readings = append(r.Readings, string(p))
	return len(p), nil
}
```

Verdict: fine
Why: the conversion to string copies the bytes
Sure: 90%

## 9. The test computer

`Gateway` is a struct with the address of the message service, and its `Send` method,
on `*Gateway`, reads that address. The test computer must not send messages to
patients: the program calls `NewReminders(nil)` there, and `Remind` should do nothing.

```go
type Sender interface {
	Send(phone, text string) error
}

type Reminders struct {
	sender Sender
}

func NewReminders(sender Sender) *Reminders {
	return &Reminders{sender: sender}
}

func (r *Reminders) Remind(phone string) error {
	if r.sender == nil {
		return nil
	}
	return r.sender.Send(phone, "See you tomorrow!")
}
```

Verdict: fine
Why: nil goes straight into an interface, so there is no type inside
Sure: 90%

## 10. No time left today

When a doctor has no free slot, the patient is offered the waiting list. Any other
error goes back to the caller. Another team writes the calendar, and its
documentation says that `FirstFree` reports a full day with `ErrNoSlot`.

```go
var ErrNoSlot = errors.New("no free slot")

type Calendar interface {
	FirstFree(doctor string) (string, error)
}

func Offer(calendar Calendar, doctor string) (string, error) {
	slot, err := calendar.FirstFree(doctor)
	if err == ErrNoSlot {
		return "waiting list", nil
	}
	return slot, err
}
```

Verdict: depends
Why: does FirstFree return ErrNoSlot itself, or wrapped in another error?
Sure: 90%

## Next time
