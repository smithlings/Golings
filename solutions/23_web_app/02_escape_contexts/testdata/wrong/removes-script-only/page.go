package escapecontexts

import "html/template"

var page = template.Must(template.New("page").Parse(`<h1 title="{{.Name}}">{{.Name}}</h1>
<a href="{{.Website}}">website</a>
<p>{{.Bio}}</p>`))
