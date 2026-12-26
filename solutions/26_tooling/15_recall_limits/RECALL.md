02_decisions/01_if_init

This is called shadowing: a new variable hides an outer one with the same
name. The compiler is content, because both are used. For a value you need
only inside the if, this form is good style. When the value has to live on,
declare it before. A test that sets a value different from the default finds
the mistake.
