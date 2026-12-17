Hints for this exercise, from far to near. Take one at a time.

## Look at what the cookie holds

Logging in puts something in the cookie that the client can also write by
hand, and /me trusts whatever it finds there. The test tries exactly that.

## The cookie should be a key, the server keeps the answer

Put a long random value in the cookie and keep a table from that value to
the user, guarded by the mutex that is already in App. Look at crypto/rand
for the random part. Set the attributes the test lists on the cookie.

## Look up on /me, delete on logout

/me finds the user through the table and answers 401 if the ID is not there.
Logout deletes that ID from the table and also sends a cookie with the same
name and path and a negative MaxAge, so the browser drops it.
