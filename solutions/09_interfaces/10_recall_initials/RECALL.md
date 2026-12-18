03_loops/03_range_string

Sender.String walks the name with an index loop and treats each byte as a
character. For ASCII names that works, but a name starting with a letter
such as an accented E or a CJK character is several bytes, so the badge
gets one broken byte instead of the letter. Ranging over the string decodes
whole runes.
