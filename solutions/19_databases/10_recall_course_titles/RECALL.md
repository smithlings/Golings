05_slices/02_make_capacity

make([]string, n) is n empty strings, not room for n. Appending after it
puts the real rows behind n blanks. make([]string, 0, n) keeps the single
allocation the count was meant to buy, with the result starting empty.
