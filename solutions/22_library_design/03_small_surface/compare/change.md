The site launches in Japan, and slugs now go into a database column of 30
bytes. Make must return at most 30 bytes:

- If the slug is longer, cut it after the last whole character that fits.
  A cut must never leave half a character behind.
- A "-" left at the end after the cut is dropped.

Most Japanese characters take 3 bytes in UTF-8, so a Japanese title of
only 10 characters already fills the column. "Go言語で作るウェブアプリケーション入門"
becomes "go言語で作るウェブア": 29 bytes, because the next character would
make 32.
