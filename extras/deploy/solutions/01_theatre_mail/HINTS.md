Ask for one hint at a time. Each is closer to the answer than the one before.

## Two questions
Reading the settings and hiding the key have nothing to do with each other. Begin with Load. Go through the variables one after the
other and collect what is wrong, without returning at the first mistake. One line in Load does not ask lookup at all.

## The key and its file
Four cases: both variables are set, none, only the one, only the other. What an editor adds at the end of a file is
one line break, and strings.TrimSpace would take more than that.

## What the error may say
The name of the variable and what belongs there are enough to repair it. Leave out what stands there now, because it can be the key. Look also at the
texts that you did not write: the error of os.ReadFile has the path in it. In an *fs.PathError, the field Err is the reason without the path.

## Who turns a value into text?
fmt asks a value for the method Format, and then it does not matter which verb somebody has written. String and GoString are only asked for
some verbs. encoding/json and the text form of log/slog ask for MarshalText. If the type Secret has these methods, it does not matter who prints
it, or inside which struct it stands. They need the receiver Secret and not *Secret, because a Config is printed as a copy.
