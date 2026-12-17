04_functions/06_defer

Withdraw locks the mutex and unlocks it on the last line, but returns early
when the balance is too low. That path never unlocks, so the next call to
any method blocks forever. A deferred Unlock right after Lock runs on every
return.
