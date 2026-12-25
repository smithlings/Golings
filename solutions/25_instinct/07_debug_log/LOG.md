# Debugging log

One entry per attempt. Copy the block below for each one. Write the
hypothesis before you run anything.

## 1. Lines are lost before they reach the stats

### Hypothesis

If ParseLine or the window dropped some fast requests, the remaining ones
would skew high, which matches "p50 looks high".

### Test

Ran TestReport and read the counts: n=20, n=11, n=5, n=4 and skipped=2
are all what the fixture holds.

### Result

Counts are right, so parsing and the window are fine. The numbers go
wrong after collection.

### Dead ends

Spent a while on Route and isID (the trailing slash on POST /orders/),
but the keys in the report already match.

## 2. Durations are not sorted when the percentile is taken

### Hypothesis

Percentile indexes into s.durations. If they were in arrival order, the
answer would be whatever request came at that position.

### Test

Read Stats(): latency.go:227 sorts every route's durations. Added a
temporary print of s.durations in Report.

### Result

Sorted. Not this.

### Dead ends

Wondered whether calling Stats() twice matters. It does not; sorting a
sorted slice changes nothing.

## 3. Off by one in percentile

### Hypothesis

Only the even counts are wrong (20 and 4; 5 and 11 are
right). That points at
the rank arithmetic, where rounding differs for even and odd n.

### Test

Worked it by hand for n=20, p=0.95: int(0.95*20) = 19, and sorted[19] is
the slowest request. Nearest rank is ceil(p*n) = 19, the 19th value,
which is index 18. For n=5, int(4.75) = 4 = ceil(4.75)-1, so it hides.

### Result

Changed to rank := ceil(p*n), index rank-1. TestReport passes.

### Dead ends

None for this one. Should have started from "which routes are wrong and
what do they have in common" instead of from the parser.
