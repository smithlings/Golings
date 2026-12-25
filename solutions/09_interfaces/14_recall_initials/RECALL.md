03_loops/03_range_string

English names have one byte per character, so code that mixes up the two works
for a long time. It breaks with the first É or 李. A range loop over a string
reads as many bytes as each character needs, and gives you the character
together with the index where it starts.
