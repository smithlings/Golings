12_goroutines/02_mutex

You wrote no go statement here, and that makes this race easy to miss:
net/http starts a goroutine for each connection. Everything that two handlers
share needs a lock, or another way to let only one in at a time. Without it,
counts get lost, and Go may even stop the program with "concurrent map
writes".
