06_structs/05_embedding

A promoted method is handy when you call it yourself. It also counts when somebody asks what the type can
do, and in Go that question is asked with interfaces, often far away: encoding/json asks for json.Marshaler, fmt asks for
fmt.Stringer. So with each embedded field, look at all of its methods and not only at the one you wanted. An
embedded time.Time does the same to a struct as the Day here.
