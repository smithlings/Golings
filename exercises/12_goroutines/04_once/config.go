// I AM NOT DONE

// Some work should happen once, on first use, however many goroutines ask
// for it. Parsing a config file or opening a client are common examples.
//
// sync.OnceValue wraps a function so the first call runs it and every later
// call (concurrent or not) gets the same result without running it again:
//
//	var loadTemplates = sync.OnceValue(func() *template.Template {
//		return template.Must(template.ParseFS(files, "*.html"))
//	})
//
//	t := loadTemplates() // parsed on the first call only
//
// sync.OnceValues does the same for a function returning (T, error), and
// sync.Once is the older form for a function with no result.
//
// Ask yourself: What happens to the other callers while the first call is still
// running?
//
// Done when: Config returns the settings to every caller, and the settings are
// loaded only once, even when many request handlers call Config at the same
// time.
package once

var loads int // how many times the file was read, checked by the test

func loadConfig() map[string]string {
	loads++
	return map[string]string{"region": "eu-west-1", "log_level": "info"}
}

// Config returns the service settings.
var Config = func() map[string]string {
	return loadConfig()
}
