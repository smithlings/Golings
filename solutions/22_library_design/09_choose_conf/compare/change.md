An editor plugin now calls Parse on every save and underlines the bad line
in the file. For that it needs the line number and the text of the line as
values, not as words in a message:

- Parse returns a *ParseError for every bad line. It has the fields Line
  (from 1), Text (the line without surrounding spaces) and Err (ErrSyntax
  or ErrDuplicate).
- errors.Is still matches ErrSyntax and ErrDuplicate, and the message still
  starts with "line N".
