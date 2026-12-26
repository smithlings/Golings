Hints for this exercise, from far to near. Take one at a time.

## When does a stream say that it failed?

Log the errors of Watch and of the first Recv for a line that does not exist. Only one of
them is set. Then ask when the web server can still choose a status: as long as it has
not sent anything.

## The first notice comes before the answer

Call Recv once before the loop. If it fails, choose the status by status.Code(err), as
in the second exercise of this chapter, and write a sentence of your own with http.Error.
Set the Content-Type only after that.

## Tell the station what the browser has

WatchRequest has a field for it. Last-Event-ID is a text, and strconv.ParseInt makes an
int64 of it. When that fails, 0 is right.

## The notice that comes again

station.proto says what the station does when there is nothing new: it sends the newest
notice again. The browser has that one, so leave out every notice whose id is not above
the last one. But flush in that round too, or the answer does not start.
