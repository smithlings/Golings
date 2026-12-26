# Predict before you run

Read orders.go, then write your answer under each question and save. The runner does
not run the tests until every question has an answer. It keeps your first answers, so
you can compare them with what the tests show.

## The old address answers 301 with the new address. Which request arrives there: which method, and how many bytes of body? What does Submit return?

A GET with 0 bytes, and Submit returns nil. The mill shows its page for visitors, with 200,
and the check for 200 is content.

Browsers did this with a 301 and a 302 from the start, although the rules then said
otherwise. The rules were changed to allow it, and Go does the same as the browsers. A 303
asks for exactly this: "I have your data, now fetch the result over there." But this mill
answers 200 when it takes an order, so here a 303 is no promise, and Submit reports it
like the other two.

## And if the old address answers 308?

A POST with the whole order. 307 and 308 were added later, for "the same request again, at
this address". The client can send the body a second time because NewRequest knows how to
start a bytes.Reader over (see GetBody in http.Request). For a body that can be read only
once, such as a file that somebody is uploading, the client would hand you the 308.

## Look at the program as it is. Which line could have noticed that something is wrong?

None that looks at the answer only. There is no error, the status is 200, and the body is
a friendly page. What gives it away is the request: resp.Request is the last one that was
sent, and its method is GET. Looking at that afterwards finds the mistake, but only if the new address
answers, and by then the request names the last address and not the first new one.
CheckRedirect decides before the client follows.

## Ready? Write yes below once your answers are final.

yes
