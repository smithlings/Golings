07_maps/01_comma_ok

Parsing a level name from a map looked fine, but a missing key returned the zero slog.Level, which is Info. A typo like verbose silently gave an Info logger. The comma ok form tells a missing name from a real one.
