10_errors/09_close_errors

Many writers collect data first and send it later. A Write without an error
then means only that the data was accepted, not that it arrived. For something
you only read, such as rows, a plain defer is fine. For something you write,
the work is done when Close has returned nil.
