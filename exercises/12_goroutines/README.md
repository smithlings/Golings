# Goroutines

A goroutine is a function call that runs on its own while the rest of the program goes
on. Writing `go` in front of a call starts one. The exercises are about the two questions
that follow: when is it finished, and what may it share with the others?

## The picture to keep in mind

Inside one goroutine, one line comes after the other. Between two goroutines there is no
order, unless your code makes one:

```
goroutine A                    goroutine B

mu.Lock()
price = 250
mu.Unlock()   --- then --->    mu.Lock()
                               fmt.Println(price)   // sure to see 250
                               mu.Unlock()
```

`mu` is a mutex, a lock that only one goroutine at a time can hold. You meet it in
exercise 02. It does two jobs. It keeps B out while A is at work, and when B gets the lock
after A, B sees everything that A wrote before `Unlock`.

If only one of the two uses the lock, both jobs are undone. B may then read 250 or an
older price. With a text or a slice it can even be something that nobody wrote. A program
that worked a thousand times like this can still go wrong the next time.

You need the rest of this section only after exercise 04. These are the things in this
chapter that make an order:

| When | this is sure to be visible |
| --- | --- |
| a goroutine begins | what was written before the line that started it |
| `wg.Wait()` returns | what the functions started with `wg.Go` wrote |
| `mu.Lock()` returns | what others wrote before they called `mu.Unlock()` |
| `once.Do(f)` returns, or a function made by `sync.OnceValue` | what `f` wrote |
| a `Load` of an atomic returns what a `Store` or an `Add` left there | what was written before that `Store` or `Add` |

A `time.Sleep` makes no order, however long it is.

## Before you take a lock

Exercises 02 to 04 share something in three ways: a mutex for values that belong
together, an atomic for one number, and a helper for work that happens once. Exercise 05
shares nothing, and needs none of them. Look for that way first.

## What to read, and when

- After 02: what may one goroutine see of another? The sections "Advice" and "Informal
  Overview" of [The Go Memory Model](https://go.dev/ref/mem), about one page. You can
  leave the formal part.
- After 03: how do I read a report of the race detector, and what can it miss? "Report
  Format" and "How To Use" in [Data Race Detector](https://go.dev/doc/articles/race_detector).
- After 05: why does Go have goroutines and not threads?
  [A short answer in the Go FAQ](https://go.dev/doc/faq#goroutines).
- After chapter 13: [How Go runs your code](../../guides/how-go-runs-your-code.md), with
  small programs whose output you guess first.
