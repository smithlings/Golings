# Triage: the clinic desk

Ten pieces of a web server for a small clinic: visits, fees, lab results. Every
request runs in its own goroutine, as always with net/http. For each piece decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for requests that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Some of these are fine, and some of the fine ones look wrong. Give yourself about
a minute each and do not run the code. Write the verdict, then why, then how sure
you are, from 50% (a coin toss) to 100%. The percent sign locks your answer, and
the runner explains that case before you go on to the next.

## 1. Your visit is booked

The desk gets its answer at once, and the patient gets a mail a little later.
`s.mail.Booked` takes about ten seconds. It stops and returns an error when its context
ends.

```go
func (s *Server) Book(w http.ResponseWriter, r *http.Request) {
	visit, err := s.diary.Add(r.FormValue("patient"), r.FormValue("slot"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	go func() {
		if err := s.mail.Booked(r.Context(), visit); err != nil {
			slog.Error("mail not sent", "visit", visit.ID, "error", err)
		}
	}()
	w.WriteHeader(http.StatusCreated)
}
```

Verdict: broken
Why: r.Context() ends when the handler returns, and the mail stops with it
Sure: 90%

## 2. What does it cost?

Fees change once a year, with a new release of the server. No other code uses the
map.

```go
var fees = map[string]int{"check-up": 4500, "vaccination": 2550, "x-ray": 8000}

func Fee(w http.ResponseWriter, r *http.Request) {
	cents, ok := fees[r.PathValue("treatment")]
	if !ok {
		http.Error(w, "no such treatment", http.StatusNotFound)
		return
	}
	fmt.Fprintf(w, "%d.%02d\n", cents/100, cents%100)
}
```

Verdict: fine
Why: after the start the map is only read, so no lock is needed
Sure: 85%

## 3. A photo of the rash

Patients send a photo before their visit. The address is open to anyone on the
internet, nothing in front of the server limits what comes in, and the server has
512 MB of memory. Photos over 2 MB are refused.

```go
const maxPhoto = 2 << 20 // 2 MB

func (s *Server) Upload(w http.ResponseWriter, r *http.Request) {
	photo, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "could not read the photo", http.StatusBadRequest)
		return
	}
	if len(photo) > maxPhoto {
		http.Error(w, "the photo is larger than 2 MB", http.StatusRequestEntityTooLarge)
		return
	}
	if err := s.save(r.Context(), photo); err != nil {
		http.Error(w, "could not save the photo", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}
```

Verdict: broken
Why: the whole body is in memory before its size is checked
Sure: 90%

## 4. Results from the lab

Only the clinic's own lab machine can reach this handler. It sends about 200 results
a day, each smaller than a kilobyte. `s.save` stores them.

```go
func (s *Server) LabResult(w http.ResponseWriter, r *http.Request) {
	var res Result
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		http.Error(w, "want a result in JSON", http.StatusBadRequest)
		return
	}
	if err := s.save(r.Context(), res); err != nil {
		http.Error(w, "could not save the result", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
```

Verdict: fine
Why: the server closes the request body itself, and the sender is trusted
Sure: 80%

## 5. A status for every request

`LogStatus` is wrapped around the whole mux. The log line should show the status that
the browser got.

```go
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func LogStatus(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Info("request", "path", r.URL.Path, "status", rec.status)
	})
}
```

Verdict: broken
Why: WriteHeader has a value receiver, so the status is stored in a copy
Sure: 85%

## 6. Staff pages

Staff pages may only be opened from the clinic's own network. Every address in there
begins with `10.`, and no address outside does. `X-Real-IP` is a header in which a proxy passes on the address of
the visitor.

```go
func StaffOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("X-Real-IP"), "10.") {
			http.Error(w, "only from inside the clinic", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
```

Verdict: depends
Why: on whether every request comes through a proxy that sets this header itself
Sure: 80%

## 7. A new patient

`*FieldError` has an `Error` method. A complete form is answered with 201, and
anything else with 422.

```go
func (f Form) check() *FieldError {
	if f.Name == "" {
		return &FieldError{Field: "name"}
	}
	if f.Phone == "" {
		return &FieldError{Field: "phone"}
	}
	return nil
}

func Register(w http.ResponseWriter, r *http.Request) {
	var f Form
	err := json.NewDecoder(r.Body).Decode(&f)
	if err == nil {
		err = f.check()
	}
	if err != nil {
		http.Error(w, "please check the form", http.StatusUnprocessableEntity)
		return
	}
	w.WriteHeader(http.StatusCreated)
}
```

Verdict: broken
Why: a nil *FieldError stored in err is not a nil error, so good forms get 422
Sure: 80%

## 8. Who is waiting where?

A screen in the hall fetches this every five seconds. It flashes when the text is not
exactly the same as the last time, and it should stay still while the numbers are the
same. `s.Patients` returns a fresh copy of the list of
people who are waiting.

```go
func (s *Server) Waiting(w http.ResponseWriter, r *http.Request) {
	perRoom := map[string]int{}
	for _, p := range s.Patients() {
		perRoom[p.Room]++
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(perRoom)
}
```

Verdict: fine
Why: encoding/json writes the keys of a map in sorted order
Sure: 75%

## 9. Nine o'clock on Tuesday

A slot has room for one patient. `Free` and `Put` each hold the lock of the diary
while they run, and `Put` writes the name into the slot. `Covers` asks the insurer over HTTP and takes about a second.

```go
func (s *Server) Reserve(w http.ResponseWriter, r *http.Request) {
	slot, patient := r.PathValue("slot"), r.FormValue("patient")
	if !s.diary.Free(slot) {
		http.Error(w, "that time is taken", http.StatusConflict)
		return
	}
	if err := s.insurer.Covers(r.Context(), patient); err != nil {
		http.Error(w, "please call the desk", http.StatusUnprocessableEntity)
		return
	}
	s.diary.Put(slot, patient)
	w.WriteHeader(http.StatusCreated)
}
```

Verdict: broken
Why: two patients can both find the slot free before either of them is put in
Sure: 90%

## 10. Your visit is cancelled

Patients who are not told come to the clinic for nothing, so this mail has to go out. It
takes about ten seconds, and the browser should not wait for it. `s.mail.Cancelled`
stops and returns an error when its context ends. `context.WithoutCancel` returns a context that does not
end when the one it was made from ends.

```go
func (s *Server) Cancel(w http.ResponseWriter, r *http.Request) {
	visit, err := s.diary.Remove(r.PathValue("id"))
	if err != nil {
		http.Error(w, "no such visit", http.StatusNotFound)
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Second)
	defer cancel()
	go func() {
		if err := s.mail.Cancelled(ctx, visit); err != nil {
			slog.Error("mail not sent", "visit", visit.ID, "error", err)
		}
	}()
	w.WriteHeader(http.StatusNoContent)
}
```

Verdict: broken
Why: the deferred cancel runs when the handler returns, which stops the mail
Sure: 80%

## Next time
