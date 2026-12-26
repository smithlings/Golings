Hints for this exercise, from far to near. Take one at a time.

## Which step are you at?

Go back to the step list in BRIEF.md, and to the last thing that worked. Start your program yourself with
`go run . week.txt` in its folder: you see more there than in the test. And print what you have, for example
`fmt.Println(line)` in the loop.

## From a line to a number

strings.TrimSpace takes the line end off, and strings.Fields gives the words of a line, so the time is the first
one. A line without any word has no first one. strings.Cut cuts the time at the colon, and strconv.Atoi makes
numbers of both parts, or gives an error.

## Count in one unit

If you add up hours and minutes apart, you get 21 hours and 85 minutes. Count only minutes, and make
hours and minutes of them at the very end, with / and %. In fmt.Printf, %02d prints a 5 as 05.

## What can go wrong, and who hears of it?

Look at three places: the words that started the program (how many are there?), the file, and each line. Atoi finds
"seven", but it is content with 60, with 5, with -1 and with +5. strings.ContainsAny finds a sign. Print the total only
when all lines are read, and put the two lines for a complaint into a small function, so that you write them once.
