# Drill: goroutines

The runner asks these cases one at a time with `golings drill`, once this chapter is
finished. For each one decide whether it is fine, broken, or whether it depends on a
fact that is not given.

## 1. How large are they?

A photo lab checks how many pixels each picture has before it prints large posters. An
order has at most 40 pictures. `size` opens the file, and it may run for several files
at once. The numbers must come in the order of the files.

```go
func Pixels(files []string, size func(file string) (width, height int)) []int {
	pixels := make([]int, len(files))
	var wg sync.WaitGroup
	for i, file := range files {
		wg.Go(func() {
			width, height := size(file)
			pixels[i] = width * height
		})
	}
	wg.Wait()
	return pixels
}
```

## 2. A label for every envelope

A photo lab prints a label for each envelope. File names are at most 100 bytes long. To
save memory, all labels are built in one buffer. `print` waits for the printer.

```go
func PrintLabels(files []string, print func(label []byte)) {
	buf := make([]byte, 0, 200)
	var wg sync.WaitGroup
	for _, file := range files {
		wg.Go(func() {
			label := append(buf, "Photo lab: "...)
			label = append(label, file...)
			print(label)
		})
	}
	wg.Wait()
}
```

## 3. Lamp and siren

Every lift has a lamp for an emergency, and some houses have a siren as well. For a
house without one, the program calls `NewPanel(lamp, nil)`. `Ring` of a `*Siren` uses
the fields of the siren.

```go
type Alarm interface{ Ring() }

type Panel struct {
	alarms []Alarm
}

func NewPanel(lamp *Lamp, siren *Siren) *Panel {
	return &Panel{alarms: []Alarm{lamp, siren}}
}

func (p *Panel) Emergency() {
	for _, a := range p.alarms {
		if a != nil {
			a.Ring()
		}
	}
}
```

## 4. The same brightness for all

A photo lab gives all pictures of an album the same brightness. It measures each picture
first and then corrects each one by the average. `light` and `correct` come from a
package that you have not seen, and they may run for several pictures at once. An album
has at least one picture and at most 40.

```go
func Even(files []string, light func(string) int, correct func(file string, average int)) {
	var mu sync.Mutex
	var wg sync.WaitGroup
	sum := 0
	for _, file := range files {
		wg.Go(func() {
			n := light(file)
			mu.Lock()
			sum += n
			mu.Unlock()
		})
	}
	wg.Wait()
	for _, file := range files {
		wg.Go(func() { correct(file, sum/len(files)) })
	}
	wg.Wait()
}
```

## 5. Rain, year by year

A garden club writes down how much rain falls on each day. The program starts with
`NewRain()`, and `Add` is called with every new measurement.

```go
type Rain struct {
	years map[int]map[string]int // year, then day, to millimetres
}

func NewRain() *Rain {
	return &Rain{years: make(map[int]map[string]int)}
}

func (r *Rain) Add(year int, day string, mm int) {
	r.years[year][day] += mm
}
```

## 6. Two printers, one queue

A photo lab has two printers. Each has a goroutine that calls `Next` as soon as its
printer is free. Every file has to be printed exactly once. The queue is filled before
the printers start. `log` may be called by both at once.

```go
type Queue struct {
	files []string
	log   func(file string)
}

func (q *Queue) Next() (file string, ok bool) {
	if len(q.files) == 0 {
		return "", false
	}
	file = q.files[0]
	q.log(file)
	q.files = q.files[1:]
	return file, true
}
```

## 7. Pictures from the archive

A photo lab gets old pictures from an archive. Each download takes a second and costs
two euros, so the program must not download a picture twice. Each order has a goroutine
of its own, which calls `Get` for one picture after the other. Several orders are worked
on at once. An order often uses the same picture for several prints. `NewCache` makes
the map, and there is enough memory for all pictures.

```go
type Cache struct {
	mu   sync.Mutex
	pics map[string][]byte
}

func (c *Cache) Get(name string, download func(string) []byte) []byte {
	c.mu.Lock()
	pic, ok := c.pics[name]
	c.mu.Unlock()
	if ok {
		return pic
	}
	pic = download(name)
	c.mu.Lock()
	c.pics[name] = pic
	c.mu.Unlock()
	return pic
}
```
