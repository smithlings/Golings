// Package admin is the back office.
package admin

import "example.com/shop/report"

// Dashboard shows the daily report.
type Dashboard struct{ Report report.Daily }
