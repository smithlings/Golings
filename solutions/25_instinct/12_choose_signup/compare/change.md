The signup form is being redesigned to show every problem next to its own
field, so the user fixes them all in one go instead of one per submit. Add

    func Problems(u User) map[string]string

It maps the name of each field with a problem to its message, using the
keys "name", "email", "password" and "age". A user who may sign up gets an
empty map. Validate keeps working as it does now.

For a user with no name, a bad email and age 9, Problems returns three
entries, and Validate still returns only the name problem.
