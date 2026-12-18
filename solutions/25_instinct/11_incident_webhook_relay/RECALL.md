13_channels/06_goroutine_leak, 17_http_client/04_timeouts and 10_errors/07_join_errors

Nothing in the ticket said "leak" or "context". The relay returned at the first failed delivery, so every other goroutine blocked on an unbuffered send for good (13/06), and the report named only that one failure (10/07). Requests were built without ctx, so a partner that never answered kept its goroutine and connection alive long after the caller gave up (17/04). Each bug alone looks harmless in a test with healthy subscribers; together, with real partners, they make the weekend memory graph.
