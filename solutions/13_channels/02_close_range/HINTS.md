Hints for this exercise, from far to near. Take one at a time.

## CountErrors never returns

Run the test and see where it hangs. The range loop in CountErrors waits
for something the goroutine in Lines never does.

## range ends only when the channel is closed

The sender knows when it has no more lines, so Lines' goroutine is the
place to close. Closing from the receiving side would risk a panic on a
later send.

## Close when the goroutine is done

Inside the goroutine, schedule close on out with defer before the loop
starts, so it runs after the last line is sent.
