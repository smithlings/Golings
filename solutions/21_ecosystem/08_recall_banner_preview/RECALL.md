01_basics/05_strings_runes

len and slicing on a string count bytes. A cut at byte N can land inside a
multi-byte character and leave invalid UTF-8, which only shows with
accented, CJK or emoji text. Cutting a []rune counts characters, so the cut
always falls between them.
