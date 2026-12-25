# Key

## a
cost: 1 minute
The list is there, everybody may read it, and nobody has touched it since the afternoon:

    -rw-r--r-- 1 mira mira 48211 Mar  9 17:10 prices.csv

So it was there at two in the morning. That was cheap and rules out cause 1. It does not
say which file the job was looking for.

## b
cost: 10 minutes
The same line again. The job may now read and change every file on the server, and it
will stay like that, because nobody remembers to take such rights away.

## c
cost: 2 minutes
The line about the prices from last night, and the one for a list that does not exist:

    import prices: open : no such file or directory
    import prices: open /srv/shop/nothing.csv: no such file or directory

Compare them character by character. In the second line the path stands between "open"
and the colon. In the first line there is nothing in that place.

## d
cost: 15 minutes
There are three differences:

    you:  user mira   folder /home/mira   LANG=en_GB.UTF-8  PRICE_LIST=/srv/shop/prices.csv
    job:  user jobs   folder /            LANG=en_GB.UTF-8

Each of them fits one of the causes 2, 3 and 4. If you already know that the path was empty,
you know which one counts. PRICE_LIST stands in the file .profile in your home folder.
The shell reads that file when you log in. A timer does not log in.

## e
cost: 3 minutes
The same line as last night. It looks as if the user jobs may not read the list. But sudo
changes two things at once: the user, and the settings, because it normally does not pass
yours on. So this check cannot tell cause 2 from cause 4.

## cause 1
verdict: wrong
Then the program would still know where to look, and the message would name that place:
open /srv/shop/prices.csv: no such file or directory. What does the message say about
the path?

## cause 2
verdict: wrong
The system has another text for that: open /srv/shop/prices.csv: permission denied. "No
such file" means that it looked and found nothing. It is a good guess whenever something
works for you and not for a job, because the two often have different rights.

## cause 3
verdict: wrong
The job does start in another folder. That does harm only when the path is relative, such
as prices.csv, and then the message would be open prices.csv: no such file or directory.
The path in the setting starts with a slash, so it is the same from every folder. Which
path did the program really use?

## cause 4
verdict: right
os.Getenv returns "" for a setting that does not exist, and no error. The program gives
that to os.Open, and the system finds no file with an empty name. The message is true and
points at the wrong thing: no file is missing, a path is.

Put the setting where the job gets it, in the file that describes the job. Then change
the program so that it stops earlier. os.LookupEnv also returns a bool, like a map does,
and says whether the setting is there. Check it once, at the start, and say "PRICE_LIST
is not set".

## order
moves: c, d
cue: zero-or-absent
Go puts the path into the errors of os.Open, so an empty place in the message is an empty
path. The other three causes would each show a path. You can see that in the log
without any check, and a second line next to it makes the gap hard to miss. After that,
one question is left: why is it empty for the job and not for you? Now the comparison
of the two is worth its 15 minutes, because you know which line to look for.

Done the other way round, d shows three differences, and you would try them one by one,
a night for each. If the message had named the right path, a and then e would have been the
better start. Programs that print a path with %q show the gap better: open "": no such
file or directory.
