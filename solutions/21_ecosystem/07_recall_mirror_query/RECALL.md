13_channels/06_goroutine_leak

FirstReply starts one goroutine per mirror and returns on the first success. The replies channel was unbuffered, so every slower mirror blocked forever sending its answer. In a long-running service that adds up on each call. A buffer with room for every sender lets them all finish.
