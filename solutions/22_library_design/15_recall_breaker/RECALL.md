06_structs/03_pointer_receivers

Go makes the copy without telling you, even when you call the method through a
pointer, as here. So the pointer that New returns does not help. If one method
of a type has to change it, give all its methods pointer receivers. Then
nobody has to remember which of them work on a copy.
