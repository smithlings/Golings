# Key

## a
cost: an hour
The import at 09:00 brought 12 deliveries, and none has an address. The drivers have lost
their new page.

So version 5.2 was not the reason. It only came at the same time.

## b
cost: a day
The answer comes the next morning: "Nothing. We only tidied up a little, and all our own
pages work."

## c
cost: 2 minutes
    id     name       address
    88213  N. Weber
    88214  P. Okafor

The address is empty in the database as well. So the page shows what is there, and the
address got lost before that.

## d
cost: 3 minutes
One of the deliveries, as it comes from Fernhill:

    {"id":88213,"name":"N. Weber","street_address":"4 Harbour Road, Hull"}

Put it next to the struct that our program reads it into. Its last change was two years
ago:

    type Delivery struct {
        ID      int    `json:"id"`
        Name    string `json:"name"`
        Address string `json:"address"`
    }

## e
cost: 20 minutes
41 files. Most of them belong to the page for the drivers. The import and its struct are
the same as in 5.1, and in every version of the last two years.

So our side did not change its mind about the JSON. That leaves the page itself, and what
arrives.

## cause 1
verdict: wrong
A wrong tag would look just like this, with an empty field and no error. But the struct
would have to be new, and d shows that it is two years old. What else can make a tag and a
key differ, when the tag stays the same?

## cause 2
verdict: right
The key was "address" and is "street_address" since this morning. json.Unmarshal finds no
field for it and leaves it out, finds no key for Address and leaves that at "". Neither of
the two is an error. That is why the log says 44 deliveries and 0 errors.

Read the new name today, and the old one as well, because it may come back. Then make the
program notice it next time. A check after decoding is enough: a delivery without an
address is an error, and the import says so with its number. DisallowUnknownFields would
have stopped this too, and also the whole import on the day when Fernhill adds a field
that nobody here needs.

## cause 3
verdict: wrong
One customer may do that, but not all 62 since six in the morning. And the JSON would have
"address":"" in it. Read the names of the keys, one by one.

## cause 4
verdict: wrong
Then the address would be in the database, and Tom's list would show it. Only what is lost
before the database is missing everywhere. Where does the address stop being there?

## order
moves: d
cue: zero-or-absent
One look at the JSON settles it, for three minutes. It lies in the middle: whatever is
wrong there comes from Fernhill, and whatever is right there gets lost at our end. Had the
address been in it under its old name, c would have been the next step, and then e.

The release of yesterday evening is a strong hint and a wrong one. Between the last good
import and the first bad one lies a whole night, and two things changed in it. Going back
costs an hour and the page, and it says less than d, even when it works. And Fernhill's
answer is honest: for them nothing has changed.
