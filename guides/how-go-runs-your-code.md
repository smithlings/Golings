# How Go runs your code

This guide is for the time after chapter 13, when your programs work and you wonder why.
Each section takes one question and has a small program. Guess what it prints before you
open the answer. To try one, copy it into a `main.go` of
[your own](getting-started.md#10-a-program-of-your-own) and start it with `go run main.go`, or with
`go run -race main.go` to let the race detector watch.

Each section ends with two kinds of facts, and you can rely on only one of them.

- Guaranteed: the language specification, the Go memory model or the documentation of a
  package says so. It is meant to hold for every Go compiler and for later versions.
- Today: how Go 1.27 does it. It explains what you see, and it may change.

The outputs come from one computer: an Intel i5-6300U with 4 logical processors, Linux,
Go 1.27.5. Where yours will differ, the text says so.

## When is one goroutine sure to see what another one wrote?

```go
package main

import "fmt"

func main() {
	var title string
	var pages int
	done := make(chan bool)
	go func() {
		title = "Emma"
		done <- true
		pages = 474
	}()
	<-done
	fmt.Println(title, pages)
}
```

Which of the two values is `main` sure to see?

<details>
<summary>Answer</summary>

```
Emma 474
```

We started it 3,000 times and got this 3,000 times. Still, only `Emma` is sure.

`title` is written before the send, the send comes before the end of the receive, and `main`
prints after the receive. So there is a chain from the write to the read. The memory model
says that the write happens before the read, and then the read must see it.

`pages` is written after the send. From then on the two goroutines go on side by side, and
nothing says which of them is first. `Emma 0` is a correct output of this program too. With
`-race` you get a report that names the line of `pages`.

</details>

These things make such an order. They are the ones you meet most in this course:

- The `go` statement, a `WaitGroup`, a mutex, `sync.Once` and an atomic. The README of chapter 12
  has [a table](../exercises/12_goroutines/README.md#the-picture-to-keep-in-mind) that says for each
  what becomes visible.
- A channel, from the sender to the receiver. A send comes before the end of the receive that takes
  the value, and a `close` comes before a receive that finds the channel closed. `<-ctx.Done()` is
  such a receive.
- A channel, from the receiver to a sender that has to wait. On an unbuffered channel, a receive
  comes before the end of its send. On a channel with room for 3 values, the first receive comes
  before the end of the fourth send, the second before the end of the fifth, and so on. So in
  `13_channels/04_semaphore`, whoever gets a place that another goroutine gave back sees what that
  one wrote before. With more than one place this does not replace a lock, because several goroutines
  are inside at once.

An atomic does more than keep a number in one piece. When a `Load` returns the value that a
`Store` put there, everything written before that `Store` is visible as well, also in plain
variables.

- Guaranteed: the order that each of these makes. No order comes from a `time.Sleep`, from a plain
  `done = true`, or from a goroutine that has probably finished by now.
- Today: that this computer shows 474.
- Practised in `12_goroutines/02_mutex`, `12_goroutines/08_reload_settings`,
  `13_channels/01_unbuffered` and `13_channels/15_seen_or_not`.
- Read more: [The Go Memory Model](https://go.dev/ref/mem#synchronization), "Synchronization".
  It has all rules of the language, with short examples. For a `WaitGroup` and the other types in
  `sync`, the documentation of each type says what it guarantees.

## I can live with an old number. What is so bad about a race?

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	visitors := 0
	go func() {
		for {
			visitors++
		}
	}()
	time.Sleep(time.Second)
	fmt.Println("visitors:", visitors)
}
```

The goroutine counts as fast as it can, for one second. What does `main` print?

<details>
<summary>Answer</summary>

```
visitors: 0
```

The compiler may work as if no other goroutine looked at `visitors`, because nothing in the
loop makes an order. Then nobody needs the counting, and it leaves it out. The program that
runs has an empty loop. With `-race` the loop is kept, and you get a large number and a report.

So a race can give you a value that is old for ever. With anything larger than one number it
gets worse:

```go
package main

import "fmt"

func main() {
	titles := []string{"Emma", "Robinson Crusoe"}
	now := titles[0]
	go func() {
		for i := range 100_000_000 {
			now = titles[i%2]
		}
	}()
	for range 100_000_000 {
		if t := now; t != titles[0] && t != titles[1] {
			fmt.Printf("%q\n", t)
			return
		}
	}
	fmt.Println("nothing odd this time")
}
```

This printed `"Robi"` in some runs and `"Emmatruesyncfil"` in others. Nobody wrote either of
them. A string consists of two parts, where the text is and how long it is, and the reader got
one part from each title. The same can happen with a slice, and a write through such a slice
changes memory that belongs to something else.

</details>

- Guaranteed: a race is a bug in the program, whatever it prints. A read of one number that
  fits a machine word gives a value that somebody wrote, though it may be an old one, and
  nobody promises that the new one ever arrives. For strings, slices, maps and interfaces
  not even that holds. Go may also stop a program when it notices a race.
- Today: this compiler leaves out this loop. Another version may keep it.
- Practised in `12_goroutines/02_mutex` and `26_tooling/04_race_witness`.
- Read more: [The Go Memory Model](https://go.dev/ref/mem#restrictions), "Implementation
  Restrictions for Programs Containing Data Races", and after it "Incorrect synchronization".

## It works, and the race detector says nothing. Is it right?

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mu sync.Mutex
	orders := 0
	go func() {
		orders = 1
		mu.Lock()
		// ... something else that needs the lock
		mu.Unlock()
	}()
	time.Sleep(100 * time.Millisecond)
	mu.Lock()
	fmt.Println("orders:", orders)
	mu.Unlock()
}
```

What does it print, and what does `go run -race main.go` say about `orders = 1`, which has no
lock?

<details>
<summary>Answer</summary>

```
orders: 1
```

The detector says nothing. In this run the goroutine wrote, locked and unlocked, and only then
did `main` get the lock. That happens to make an order. Now put `time.Sleep(time.Second)` in
front of `orders = 1`, and `time.Sleep(2 * time.Second)` at the end of `main`. The mistake is the
same, `main` comes first, and you get the report.

The race detector looks at what happens in one run. When it reports a race, there is one. When it
is quiet, it saw none this time. It knows nothing about other runs, or about code that did not run.

</details>

A program without a race can be wrong as well. Two atomic steps in a row are two steps, and
somebody can come in between.

So read the code. For each variable that two goroutines use, say who writes it, who reads it, and
what makes the order. If you have to say "it has always been fast enough", there is none.

- Guaranteed: nothing follows from a quiet detector or from many good runs.
- Today: the runner of this course switches the detector on. In your own programs that is up to
  you: `go test -race`, with tests that really do things at the same time.
- Practised in `12_goroutines/03_atomic_counter`, `13_channels/15_seen_or_not` and
  `25_instinct/10_mixed_race_stats`.
- Read more: [Data Race Detector](https://go.dev/doc/articles/race_detector#How_To_Use), "How
  To Use" and "Typical Data Races".

## Do my goroutines share this value at all?

```go
package main

import "fmt"

type Order struct {
	Table  int
	Guests [2]string
	Drinks []string
	Extras map[string]int
}

func main() {
	a := Order{
		Table:  4,
		Guests: [2]string{"Ida", "Ben"},
		Drinks: []string{"tea", "milk"},
		Extras: map[string]int{"sugar": 1},
	}
	b := a
	b.Table = 9
	b.Guests[0] = "Zoe"
	b.Drinks[0] = "water"
	b.Extras["sugar"] = 5
	fmt.Println(a)
}
```

Four changes to `b`. Which of them show up in `a`?

<details>
<summary>Answer</summary>

```
{4 [Ida Ben] [water milk] map[sugar:5]}
```

`b := a` copies each field. The copy of a number or a text is complete, and an array is copied
element by element. A slice, a map, a pointer and a channel are only a reference to something else,
and the copy refers to the same thing.

</details>

Passing an argument, sending on a channel and `range` copy in the same way. So a goroutine that
got "its own" `Order` still shares the drinks and the extras. Ask this for each field, and use
`slices.Clone` or `maps.Clone` where the answer is wrong. A function literal shares even more: it
uses the variables around it themselves, not copies.

Sharing is harmless when nobody writes. And two goroutines may write to different elements of
one slice, because each element is a variable of its own. This does not hold for a map.

- Guaranteed: all of it.
- Today: how much room `append` leaves when it makes a new array. So do not guess whether two
  slices still share one after an `append`.
- Practised in `05_slices/03_append_aliasing`, `06_structs/02_shallow_copy`,
  `12_goroutines/05_results_by_index` and `12_goroutines/12_recall_roster`.
- Read more: the specification, [Representation of values](https://go.dev/ref/spec#Representation_of_values).

## Are goroutines threads, and what does a waiting one cost?

```go
package main

import (
	"fmt"
	"runtime"
	"runtime/pprof"
	"time"
)

func main() {
	stop := make(chan bool)
	for range 10_000 {
		go func() { <-stop }()
	}
	time.Sleep(time.Second) // now all of them wait

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Println("goroutines:", runtime.NumGoroutine())
	fmt.Println("threads:", pprof.Lookup("threadcreate").Count())
	fmt.Println("stacks:", m.StackInuse/1_000_000, "MB")
}
```

A thread is what the operating system runs, and it is the system that shares out the
processors among threads. How many threads does this program need for its 10,000 goroutines?

<details>
<summary>Answer</summary>

```
goroutines: 10001
threads: 5
stacks: 20 MB
```

The number of threads was between 4 and 6. Go puts many goroutines on few threads, one after the
other. A goroutine that waits for a channel, a lock, a timer or the network is taken off its
thread, and another one goes on there. While it waits it needs no processor and no thread, only
its stack, the memory for its local variables. Here that is 2 KB each.

</details>

What a waiting goroutine holds on to usually costs more than the goroutine: a connection, a
file, a large slice. If it waits for something that never comes, all of that stays until the
program ends. Go 1.27 has a profile named `goroutineleak` that finds many of these, but not all.

- Guaranteed: a goroutine runs on its own in the same memory as the others, and the program ends
  when `main` returns, without waiting for them. The specification says nothing about threads
  of the operating system, about sizes or about whose turn it is.
- Today: a stack usually begins at about 2 KB, and it grows when it has to. Some waiting does hold
  a thread, such as reading a file. Then Go uses another thread for the other goroutines.
- Practised in `13_channels/04_semaphore`, `13_channels/06_goroutine_leak` and
  `13_channels/10_first_restart_every_week`.
- Read more: [Why goroutines instead of threads?](https://go.dev/doc/faq#goroutines). If you want
  to know it exactly: "Scheduler structures" in the
  [notes of the runtime's authors](https://go.dev/src/runtime/HACKING.md).

## Does the program get faster with more goroutines?

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	runtime.GOMAXPROCS(1) // only one goroutine runs at any moment
	start := time.Now()
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() { time.Sleep(time.Second) }) // like waiting for a server
	}
	wg.Wait()
	fmt.Println(time.Since(start).Round(100 * time.Millisecond))
}
```

1,000 jobs of one second, and one processor. How long does it take?

<details>
<summary>Answer</summary>

```
1s
```

All of them wait at the same time, and waiting needs no processor. If each job computed for a
second instead, the 1,000 would take turns, and the program would need 1,000 seconds. With four
processors it would need 250 at best. Often two of the processors that Go counts share one core,
and then it takes longer.

</details>

Two words help here. Jobs are concurrent when several have begun and are not finished yet.
They are parallel when several run in the same moment. Goroutines make a program concurrent. How
parallel it can be is up to the number of processors, and `runtime.GOMAXPROCS(0)` tells you how
many Go uses.

So ask first whether the work waits or computes. If it waits, many goroutines help, and the
limit comes from the other side: how many requests does the server allow? If it computes, more
goroutines than processors make nothing faster, and each one needs memory for its half-finished
work. We let 48 pieces of work compute on our computer. One goroutine at a time needed about 6
seconds. Four needed about 2, and so did 48.

- Guaranteed: at most `GOMAXPROCS` threads run Go code at the same moment. The specification does
  not promise that goroutines take fair turns.
- Today: Go interrupts a goroutine that has been computing for about 10 ms, so that others get
  a turn. On Linux, `GOMAXPROCS` takes the CPU limit of a container into account, if go.mod says
  `go 1.25` or later. `runtime.NumCPU` does not, so it is the wrong number for this.
- Practised in `12_goroutines/06_mixed_top_words`, `13_channels/07_worker_pool` and
  `13_channels/16_waiting_or_computing`.
- Read more: [Why doesn't my program run faster with more CPUs?](https://go.dev/doc/faq#parallel_slow)
  and [runtime.GOMAXPROCS](https://pkg.go.dev/runtime#GOMAXPROCS).

## Stack or heap: who decides?

Each goroutine has a stack. A function that is called gets a piece of it for its local variables,
and that piece is free again as soon as the function returns. The heap is for what is needed
longer. Getting memory there is called an allocation, and the garbage collector has to clean it up.

```go
package main

import (
	"fmt"
	"testing"
)

var last *int

func withNew() int {
	p := new(int)
	*p = 41
	return *p + 1
}

func withVar() {
	n := 41
	last = &n
}

func main() {
	fmt.Println("withNew:", testing.AllocsPerRun(1000, func() { withNew() }))
	fmt.Println("withVar:", testing.AllocsPerRun(1000, withVar))
}
```

How many allocations does each function make for one call?

<details>
<summary>Answer</summary>

```
withNew: 0
withVar: 1
```

The compiler decides, and it asks how long a value is needed. How you made it does not count.
Nobody needs `*p` after `withNew`, so it stays on the stack, although it was made with `new`.
`last` still points to `n` after `withVar`, so `n` has to go to the heap, although it looks
like a local variable. `go build -gcflags=-m main.go` tells you: "new(int) does not escape" and
"moved to heap: n".

</details>

A pointer is not faster as a rule. It saves copying a large value, and it may send the value to the
heap. Copying a few numbers costs almost nothing. First decide by meaning: does somebody have to
change the original? After that, measure, and only where the program is too slow.

- Guaranteed: a variable lives as long as something refers to it. So `return &n` is safe. The
  specification does not mention a stack or a heap, and your program is right with either.
- Today: which values go to the heap. It changes: Go 1.25 and 1.26 both keep more slices on the
  stack than the version before.
- Practised in `14_testing/10_value_or_pointer` and `24_idioms/08_allocation_budget`.
- Read more: [How do I know whether a variable is allocated on the heap or the stack?](https://go.dev/doc/faq#stack_or_heap)

## What does the garbage collector have to do?

```go
package main

import (
	"fmt"
	"runtime"
)

var line []byte

func main() {
	for range 1_000_000 {
		line = make([]byte, 1024) // nobody can reach the one before it any more
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Println("asked for:", m.TotalAlloc/1_000_000, "MB")
	fmt.Println("in use:", m.HeapInuse/1_000_000, "MB")
	fmt.Println("collections:", m.NumGC)
}
```

The program asks for a gigabyte, 1 KB at a time. About how much does it use at the end?

<details>
<summary>Answer</summary>

```
asked for: 1024 MB
in use: 8 MB
collections: 111
```

The first line is always the same. In 100 runs on a busy computer, the second was between 1 and
76 MB, half of the time below 14. The number of collections went from about 60 to more than 250.

The collector starts from the variables that your program can still use, follows each pointer, and
marks what it finds. The rest is garbage, and its memory is used again. Here it finds one line
each time, so a hundred collections cost little.

</details>

Two things make it work harder: how much new memory you ask for, because that decides how often it
runs, and how much you keep, above all how many pointers, because it has to follow each of them.

It frees what nobody can reach, and it cannot know that you will not need something again. So memory
grows in a Go program when something is still reachable: a map that only grows, three lines cut
out of a large file, a goroutine that waits for ever.

- Guaranteed: you never free memory by hand, and nothing disappears while you can reach it. The
  specification calls Go garbage-collected, and does not say when or how.
- Today: it works mostly while your program runs, and stops it only for short moments. It begins
  when the heap has grown to about twice what was still in use the last time (`GOGC=100`), and
  not below about 4 MB. `GOMEMLIMIT` sets a soft limit: Go collects more often to stay below it,
  and can still go over it. Go 1.26 brought a new way to look through small values, named Green
  Tea, which usually costs less time. What you have read here stayed the same.
- Practised in `05_slices/04_copy_clone` and `26_tooling/12_growing_archive`.
- Read more: [A Guide to the Go Garbage Collector](https://go.dev/doc/gc-guide), from the start to
  "GOGC". It says that it describes Go 1.19.

## What this guide leaves out

- The formal part of the memory model. Its authors advise you not to need it: use a channel or a
  lock, and do not be clever.
- `sync.Cond`, `sync.Map`, `sync.Pool`, and other tools that have promises of their own. The
  [documentation of `sync`](https://pkg.go.dev/sync) says for each what it guarantees.
- How to tune the garbage collector, and how to read a trace of the scheduler.
- `unsafe` and cgo, where fewer of these promises hold.
