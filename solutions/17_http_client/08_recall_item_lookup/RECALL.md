10_errors/03_sentinel_errors

Get wrapped ErrNotFound with the item id, as it should, but GetOrDefault
compared the result with ==. A wrapped error is a different value, so the
comparison was never true and a missing item came back as an error. The fix
is errors.Is, which looks through the wrapping.
