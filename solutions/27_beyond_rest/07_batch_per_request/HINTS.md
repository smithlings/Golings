Hints for this exercise, from far to near. Take one at a time.

## Look for a place that knows all lessons

A lessonResolver knows one lesson. Lessons of queryResolver knows them all, and it runs once
for each answer. What you make there lives exactly as long as the answer.

## Do not ask there yet

Not every client wants teachers, and Teacher only runs for one who does. So make something
that can ask later, and give the same one to each lessonResolver. Collect the ids there,
each once.

## Once, also when many ask at the same time

sync.OnceValue from 12_goroutines runs a function at the first call and keeps the
result. The others wait for it. sync.OnceValues does the same for a function with two
results, here the map and the error. Inside, call Teachers with the ids and the ctx of
Lessons. Teacher of lessonResolver then calls that function and picks its own name.
