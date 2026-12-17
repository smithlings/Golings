02_decisions/01_if_init

Load wrote workers, err := intFrom(...) in an if statement, which made a new workers that lived only in that if. The parsed WORKERS value was checked and then thrown away, and the outer workers stayed at the default. Declaring workers before the if and assigning with = kept the value.
