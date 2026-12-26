// A parcel service has two pages that are slow. One shows all parcels of a day. The other shows the
// latest 20 parcels of a shop. Both read the table parcels, which gets a few hundred new rows a day:
//
//	CREATE TABLE parcels (
//		id        bigint PRIMARY KEY,
//		shop      int NOT NULL,
//		label     text NOT NULL,
//		delivered timestamptz NOT NULL
//	);
//	CREATE INDEX parcels_delivered ON parcels (delivered);
//
// "But there is an index", says the colleague who wrote the pages. plans.txt has what Postgres
// says about it: EXPLAIN ANALYZE runs a query and shows each step, with the rows it returned and
// the rows it threw away. The README of the pack explains how to read that, in the section "Reading
// a plan" (extras/postgres/README.md). When a test fails, it shows the plan of your query.
//
// Ask yourself: How many rows did Postgres read, and how many did you want?
//
// Done when: both lists have the same parcels as before, and for each of them Postgres reads at
// most 1,500 rows more than the list has, and at most 200 pages of 8 kB. The table in the tests has
// 200,000 rows on about 2,700 pages.
//
//   - Day returns each Parcel of a day, from day, which is midnight UTC, until just before
//     the next midnight, by delivered and then id.
//   - Latest returns the 20 parcels of a shop that were delivered last, the last one first, and the
//     higher id first if two have the same time. It is quick for every shop, large or small, open or closed.
//   - Indexes holds the SQL for new indexes, if you need any. The tests run it once, before the lists.
package parcellists

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Indexes has one or more CREATE INDEX statements, with a semicolon after each. Every index makes
// each new parcel a little slower.
const Indexes = `CREATE INDEX parcels_shop_delivered ON parcels (shop, delivered);`

// Parcel is one line of a list.
type Parcel struct {
	ID        int64
	Shop      int
	Label     string
	Delivered time.Time
}

// Day returns the parcels that were delivered on a day in UTC.
func Day(ctx context.Context, pool *pgxpool.Pool, day time.Time) ([]Parcel, error) {
	return parcels(ctx, pool, `
		SELECT id, shop, label, delivered FROM parcels
		WHERE delivered >= $1 AND delivered < $2
		ORDER BY delivered, id`, day, day.AddDate(0, 0, 1))
}

// Latest returns the 20 parcels of a shop that were delivered last.
func Latest(ctx context.Context, pool *pgxpool.Pool, shop int) ([]Parcel, error) {
	return parcels(ctx, pool, `
		SELECT id, shop, label, delivered FROM parcels
		WHERE shop = $1
		ORDER BY delivered DESC, id DESC LIMIT 20`, shop)
}

func parcels(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) ([]Parcel, error) {
	rows, _ := pool.Query(ctx, sql, args...) // CollectRows returns this error too
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Parcel])
	if err != nil {
		return nil, fmt.Errorf("list parcels: %w", err)
	}
	return list, nil
}
