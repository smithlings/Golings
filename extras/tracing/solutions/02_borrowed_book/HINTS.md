Ask for one hint at a time. Each is closer to the answer than the one before.

## Follow the ID
A trace holds together because each new span learns the IDs of its parent. Inside a service they travel in ctx. Go through the
picture from top to bottom: at which three places does the ctx of the parent not arrive?

## Between the services
A ctx does not travel through the network, but headers do. The one who asks writes them, the one who answers reads them, and
it reads them before it starts its span. That holds for the desk too: somebody may have asked it.

## After the answer
context.Background() knows nothing of the trace. r.Context() knows it, and is over as soon as the reader has the answer. You need the
values of the one and the long life of the other. The same exercise that the text names had this for work that comes after the end.
