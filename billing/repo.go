package billing

import (
	"context"

	"github.com/jackc/pgx/v4/pgxpool"

	"taxi/platform"
)

type Repo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) *Repo {
	return &Repo{db: db}
}

func (r *Repo) AddPromo(ctx context.Context, p Promo) error {
	_, err := r.db.Exec(ctx, "INSERT INTO promos (code, off, max_uses) VALUES ($1, $2, $3)", p.Code, p.Off, p.MaxUses)
	if platform.IsUnique(err, "") {
		return platform.Conflict("already there")
	}
	return err
}

func (r *Repo) Redeem(ctx context.Context, code, tripID string) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	var off int
	err = tx.QueryRow(ctx, "SELECT off FROM redemptions WHERE trip_id = $1", tripID).Scan(&off)
	if err == nil {
		return off, nil
	}
	if !platform.IsNoRows(err) {
		return 0, err
	}
	err = tx.QueryRow(ctx, "UPDATE promos SET used = used + 1 WHERE code = $1 AND used < max_uses RETURNING off", code).Scan(&off)
	if platform.IsNoRows(err) {
		var exists bool
		if err = tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM promos WHERE code = $1)", code).Scan(&exists); err != nil {
			return 0, err
		}
		if exists {
			return 0, platform.Conflict("used up")
		}
		return 0, platform.Bad("bad code")
	}
	if err != nil {
		return 0, err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO redemptions (trip_id, code, off) VALUES ($1, $2, $3)", tripID, code, off); err != nil {
		return 0, err
	}
	return off, tx.Commit(ctx)
}

func (r *Repo) Release(ctx context.Context, tripID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var code string
	err = tx.QueryRow(ctx, "DELETE FROM redemptions WHERE trip_id = $1 RETURNING code", tripID).Scan(&code)
	if platform.IsNoRows(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "UPDATE promos SET used = used - 1 WHERE code = $1 AND used > 0", code); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repo) Promo(ctx context.Context, code string) (Promo, error) {
	var p Promo
	err := r.db.QueryRow(ctx, "SELECT code, off, max_uses, used FROM promos WHERE code = $1", code).Scan(&p.Code, &p.Off, &p.MaxUses, &p.Uses)
	if platform.IsNoRows(err) {
		return Promo{}, platform.NotFound("bad code")
	}
	return p, err
}

func (r *Repo) AddReceipt(ctx context.Context, rec Receipt) (Receipt, error) {
	rec.ID = platform.NewID()
	err := r.db.QueryRow(ctx, `INSERT INTO receipts (id, trip_id, rider_id, driver_id, fare, tip, method)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING created_at`,
		rec.ID, rec.TripID, rec.RiderID, rec.DriverID, rec.Fare, rec.Tip, rec.Method).Scan(&rec.CreatedAt)
	if platform.IsUnique(err, "") {
		return Receipt{}, platform.Conflict("already paid")
	}
	return rec, err
}

func (r *Repo) Receipts(ctx context.Context, driverID string) ([]Receipt, error) {
	rows, err := r.db.Query(ctx, `SELECT id, trip_id, rider_id, driver_id, fare, tip, method, created_at FROM receipts
		WHERE driver_id = $1 ORDER BY created_at DESC, id LIMIT 200`, driverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Receipt{}
	for rows.Next() {
		var rec Receipt
		if err = rows.Scan(&rec.ID, &rec.TripID, &rec.RiderID, &rec.DriverID, &rec.Fare, &rec.Tip, &rec.Method, &rec.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *Repo) Payout(ctx context.Context, driverID string) (Payout, error) {
	var p Payout
	err := r.db.QueryRow(ctx, `SELECT
			COALESCE(sum(fare + tip), 0),
			count(*),
			COALESCE(sum(tip), 0),
			COALESCE(sum(fare + tip) FILTER (WHERE method = 'cash'), 0),
			COALESCE(sum(fare + tip) FILTER (WHERE method = 'card'), 0)
		FROM receipts WHERE driver_id = $1`, driverID).Scan(&p.Payout, &p.Receipts, &p.Tips, &p.Cash, &p.Card)
	return p, err
}
