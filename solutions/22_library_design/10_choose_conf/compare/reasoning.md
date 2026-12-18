The plugin needs data, and the error is where the data has to live.

{b} already returns a type with a Line field and an Unwrap method. The
change adds one field and fills it where the error is made. Callers that
use errors.Is do not notice.

{a} has no place to put a number. Its line number exists only inside a
string made by fmt.Errorf. The tempting fix is for the plugin to cut
"line 2: " out of err.Error(), and then the wording of the message is API:
the next person who improves it breaks the plugin without a compile error.
The honest fix is to build the type {b} started with, which touches every
place that makes an error and adds an exported name. Both end in the same
code, but {a} pays for it at the moment when callers are already waiting.

{a} is the better start when callers only ever ask which kind of failure
it was. Say a command line tool maps each kind to an exit code and prints
the message as it is. Then a line number is just text, a ParseError is one
more exported name to keep forever, and a wrapped sentinel is all the
structure the package needs.

Neither is wrong. Structure pays off when someone will use the pieces of
an error, and costs something when someone only reads it.
