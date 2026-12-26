Finance and fraud both want something from the same events. Two new
functions:

- Ledger(e) int is the change to the user's balance in cents: a purchase
  gives minus its amount, a refund gives plus its amount, a signup gives 0.
- NeedsReview(e) bool is true for a purchase of more than 500.00 and for a
  refund of more than 100.00, and false for everything else.

Describe stays as it is.
