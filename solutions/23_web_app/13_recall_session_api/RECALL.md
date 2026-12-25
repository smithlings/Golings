08_json/02_unexported_fields

encoding/json is another package, and no package can use the unexported fields
of yours. It does not report them, because a hidden field can be hidden on
purpose. So check the JSON itself in a test. Looking at the struct in Go shows
a value that the client never receives.
