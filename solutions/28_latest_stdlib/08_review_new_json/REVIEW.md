# Review: the new JSON package

A nursery sells plants to garden centres. Their programs fetch its price list and send it
orders, all in JSON. A colleague asks for your review. The tests are green. The whole
change is in `change.diff`, with the line numbers of the new files.

> **Switch to encoding/json/v2**
>
> Go 1.27 has it, it is faster at reading, and we would have to do it some day. `List`
> gets shorter, because a nil slice is now `[]` without our help. I added a plant without
> pots to the test for that, and one for `Version`, which had none. No signature and no tag
> changes, so the garden centres will not notice anything.

03_json_v2 has the first three of these differences:

- A name must match its tag exactly. v1 also took it with other capitals.
- A nil slice becomes `[]`, and a nil map `{}`. In v1 both were `null`.
- A name that is there twice, or text that is not UTF-8, is an error.
- `omitempty` leaves out what would be `""`, `[]`, `{}` or `null`. v1 also left out `0` and
  `false`.

One more difference matters here, and your colleague did not know about it.
`go doc encoding/json` lists all of them under "Migrating to v2". Look there before you read
the change.

Comment on what you would want changed before this is merged. A good review finds
the problems and leaves the rest alone: some lines look odd and are fine, and some
could be nicer but are not worth your colleague's time. The runner counts what you
find and also your false alarms.

Write one comment per line, as `file:line` and a sentence that says what goes
wrong for whom, for example `store.go:12 two buyers can get the last ticket`.
Then write yes under the last heading.

## Your comments

nursery.go:20 plants that nobody counts now get "left":0, and the programs let nobody order them
nursery.go:31 the order of a map changes, so the version does too, and forty programs fetch the whole list every minute
nursery.go:43 two programs write Count, which is now ignored, so an order for 40 becomes an order for 1

## Next time
When a package is replaced, go through its list of differences and look for each one in all of the code.

## Ready? Write yes below once your answers are final.
yes
