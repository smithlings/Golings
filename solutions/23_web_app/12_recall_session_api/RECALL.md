08_json/02_unexported_fields

Account had a csrfToken field with a json tag, but encoding/json only reaches exported fields. The endpoint returned the name and no token, and no error was reported anywhere, the same silent loss as in the earlier exercise. Exporting the field fixed it.
