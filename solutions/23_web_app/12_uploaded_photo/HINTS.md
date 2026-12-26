Hints for this exercise, from far to near. Take one at a time.

## Who wrote this?
Go through the handler and mark each value that comes from the request: Filename, Size, the type. For
each one ask who wrote it down, and when you get to know it. Size is measured by Go and
is true, but by then the whole body is here.

## A limit that works while you read
18_http_server/11_server_limits put a limit on a body of JSON, and it works for a form too. Two
things are different here. The form around the photo needs some bytes of its own, so the limit
of the body is not the limit of the photo. And r.FormFile returns the error of the limit, so
there it has to become the 413. The number that ParseMultipartForm takes is no limit: it says how
much stays in memory.

## Ask the bytes
A JPEG begins with other bytes than a PNG or a web page. http.DetectContentType knows them. It
looks at 512 bytes at most, and a small photo has fewer: io.ReadFull tells you how many
came. You have read these bytes now, so the photo has to begin at the start again before you
save it. The file from FormFile has Seek for that. The first bytes only show how a file begins. To
know that it is a whole picture, you would have to decode it with the package image.

## A name that nobody else has
Go cuts the folders off the Filename, so ../ does no harm here. But two phones both say
image.jpg. A name from the clock or from a counter can come twice. rand.Text from
crypto/rand gives you one that does not. Put the ending behind it that fits the type you found.
