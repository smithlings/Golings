Other teams want their own download formats, such as Markdown or XML,
without sending changes to this package. Write gets a companion that they
call from their own package's init:

    Register(name string, write func(w io.Writer, rows [][]string) error)

After Register("md", f), Write(w, "md", rows) calls f. The built-in formats
keep working. Registering a name that is already taken panics, as it does in
database/sql, so a clash shows at start-up.
