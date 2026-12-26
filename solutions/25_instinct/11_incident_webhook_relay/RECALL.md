13_channels/06_goroutine_leak, 17_http_client/04_timeouts and 10_errors/07_join_errors

The ticket did not name any of these ideas, and real ones never do. It
described what somebody saw: memory that grows, partners that hear nothing.
Each bug alone is hard to notice, and with healthy subscribers a test shows
none of them. So test the bad cases on purpose: one subscriber that fails, one
that never answers, and a caller that gives up.
