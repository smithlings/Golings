12_goroutines/02_mutex

Request handlers run on their own goroutines, so the visit counter map was written and read by many of them at once. The Tracker had no lock next to its map, just as Views did in the mutex exercise, so counts were lost and the race detector reported it.
