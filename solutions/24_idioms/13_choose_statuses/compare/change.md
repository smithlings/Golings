Support wants a drop-down with every order status, in order, and the
payment provider's webhook sends the status as a name. A new status comes
with it. Orders gets:

- Refunded, after Delivered. A refunded order cannot be cancelled.
- All() returns every status in order. Changing the slice it returns must
  not change what the next call returns.
- Parse(name) is the reverse of String, and returns an error for a name
  that is not a status.

The drop-down must never miss a status, and a status must never show up
without a name.
