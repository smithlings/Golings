10_errors/09_close_errors

The export wrote to an upload that sends its data on Close. A bare defer w.Close() dropped that error, so Export reported success for an upload that failed. The fix is the same as before: a named result and errors.Join, so the write and close errors both survive.
