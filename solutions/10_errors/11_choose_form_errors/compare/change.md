The signup page becomes a JavaScript form that wants the mistakes as data
and paints each one next to its field. A new function reads them out of the
error Validate returns:

    Fields(err) map[string]string    // field name -> reason

For a form with no name and a too long bio it returns
{"name": "required", "bio": "too long"}. It returns an empty map for nil,
and also when err comes from somewhere else, such as a database error.
The error may be wrapped by the caller.
