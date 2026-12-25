// Wrong: another way to calculate the day, and the index on delivered is still of no use.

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
		WHERE date_trunc('day', delivered, 'UTC') = $1
		ORDER BY delivered, id`, day)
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
