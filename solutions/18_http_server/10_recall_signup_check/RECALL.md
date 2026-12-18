10_errors/07_join_errors

Returning at the first failing check reports one problem per round trip.
The same fix as before applies in an HTTP handler: collect every error that
applies and return errors.Join(...). errors.Is still finds each sentinel in
the joined value, and its text has one line per error, which is what the 422
body shows.
