Ops now keep the weights file by hand. People put notes in it and leave
blank lines, and one typo should not hide the next three. Weights changes:

- Blank lines, and lines that start with "#" once the spaces are trimmed,
  are skipped. Spaces around a number are ignored.
- Every bad line is reported, not only the first, each as "line 3: ...".
  Line numbers still count the skipped lines.

Ports does not change. That file is written by a deploy script, and a
comment or a blank line in it means something went wrong, so it must still
stop at the first bad line.
