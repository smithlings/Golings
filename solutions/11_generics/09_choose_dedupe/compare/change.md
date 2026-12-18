Tags typed by people are messy. From next month UniqueTags compares them
without case and without surrounding spaces, drops empty tags, and keeps
the first spelling, trimmed:

    UniqueTags([]string{" Go", "go ", "", "Rust", "RUST"})  ->  ["Go", "Rust"]

Group IDs are numbers and stay exactly as they are.
