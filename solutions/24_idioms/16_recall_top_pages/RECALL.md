05_slices/06_sort_func

slices.SortFunc does not promise to keep equal elements in the order they came
in. So a comparison that returns 0 for two different rows leaves their place
open, and a report can change although the numbers did not. Go on comparing
until only identical rows are equal.
