# Predict before you run

Read reminder.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## The gateway refuses a message. In which places of the span does the phone number stand now?

In three: in the attribute patient.phone, in the event that RecordError adds, and in the description of the
status. The last two have the text of the error, and the gateway repeats in it what it was asked to
do. The name of the patient and the token are in there as well.

## A colleague deletes the attributes patient.phone and url.full and gives the span a fixed name. Is the span clean now?

Only as long as every message goes out. With the first error, the text of the error brings the number, the
name and the token back. Error texts come from others, and you do not know what will be in them tomorrow. So
the span gets one word from a short list, and the full text goes back to the caller.

## Ready? Write yes below once your answers are final.

yes
