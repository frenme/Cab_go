package rides

import (
	"context"
	"time"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"

	"taxi/platform"
)

type Repo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) *Repo {
	return &Repo{db: db}
}

const tripColumns = `id, rider_id, rider_name, driver_id, driver_name, car, plate, from_area, to_area, note,
	base_fare, fare, surge, promo_code, stars, rated, status, steps, created_at`

func scanTrip(row pgx.Row) (Trip, error) {
	var t Trip
	err := row.Scan(&t.ID, &t.RiderID, &t.RiderName, &t.DriverID, &t.DriverName, &t.Car, &t.Plate, &t.From, &t.To, &t.Note,
		&t.BaseFare, &t.Fare, &t.Surge, &t.Promo, &t.Stars, &t.Rated, &t.Status, &t.Steps, &t.CreatedAt)
	return t, err
}

func collect(rows pgx.Rows) ([]Trip, error) {
	defer rows.Close()
	out := []Trip{}
	for rows.Next() {
		t, err := scanTrip(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repo) Insert(ctx context.Context, t Trip) error {
	_, err := r.db.Exec(ctx, `INSERT INTO trips (id, rider_id, rider_name, from_area, to_area, note, base_fare, fare, surge, promo_code, status, steps)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		t.ID, t.RiderID, t.RiderName, t.From, t.To, t.Note, t.BaseFare, t.Fare, t.Surge, t.Promo, Open, []string{Open})
	if platform.IsUnique(err, "trips_rider_out") {
		return platform.Conflict("already out")
	}
	return err
}

func (r *Repo) Get(ctx context.Context, id string) (Trip, error) {
	t, err := scanTrip(r.db.QueryRow(ctx, "SELECT "+tripColumns+" FROM trips WHERE id = $1", id))
	if platform.IsNoRows(err) {
		return Trip{}, platform.NotFound("missing trip")
	}
	return t, err
}

func (r *Repo) RiderOut(ctx context.Context, riderID string) (bool, error) {
	var out bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM trips WHERE rider_id = $1
		AND status IN ('open', 'accepted', 'arrived', 'riding'))`, riderID).Scan(&out)
	return out, err
}

func (r *Repo) DriverBusy(ctx context.Context, driverID string) (bool, error) {
	var busy bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM trips WHERE driver_id = $1
		AND status IN ('accepted', 'arrived', 'riding'))`, driverID).Scan(&busy)
	return busy, err
}

func (r *Repo) OpenIn(ctx context.Context, area string) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, "SELECT count(*) FROM trips WHERE status = 'open' AND from_area = $1", area).Scan(&count)
	return count, err
}

func (r *Repo) OpenByArea(ctx context.Context) (map[string]int, error) {
	rows, err := r.db.Query(ctx, "SELECT from_area, count(*) FROM trips WHERE status = 'open' GROUP BY from_area")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var area string
		var count int
		if err = rows.Scan(&area, &count); err != nil {
			return nil, err
		}
		out[area] = count
	}
	return out, rows.Err()
}

func (r *Repo) Assign(ctx context.Context, tripID string, d FleetDriver) (Trip, error) {
	t, err := scanTrip(r.db.QueryRow(ctx, `UPDATE trips SET status = 'accepted', driver_id = $2, driver_name = $3, car = $4, plate = $5,
			steps = array_append(steps, 'accepted'), updated_at = now()
		WHERE id = $1 AND status = 'open' RETURNING `+tripColumns, tripID, d.ID, d.Name, d.Car, d.Plate))
	if platform.IsUnique(err, "trips_driver_active") {
		return Trip{}, platform.Conflict("busy")
	}
	if platform.IsNoRows(err) {
		return Trip{}, platform.Conflict("taken")
	}
	return t, err
}

func (r *Repo) Advance(ctx context.Context, tripID, driverID, from, to string) (Trip, bool, error) {
	t, err := scanTrip(r.db.QueryRow(ctx, `UPDATE trips SET status = $4, steps = array_append(steps, $4::text), updated_at = now()
		WHERE id = $1 AND driver_id = $2 AND status = $3 RETURNING `+tripColumns, tripID, driverID, from, to))
	if platform.IsNoRows(err) {
		return Trip{}, false, nil
	}
	return t, err == nil, err
}

func (r *Repo) Cancel(ctx context.Context, tripID, riderID string) (Trip, bool, error) {
	t, err := scanTrip(r.db.QueryRow(ctx, `UPDATE trips SET status = 'cancelled', steps = array_append(steps, 'cancelled'), updated_at = now()
		WHERE id = $1 AND rider_id = $2 AND status = 'open' RETURNING `+tripColumns, tripID, riderID))
	if platform.IsNoRows(err) {
		return Trip{}, false, nil
	}
	return t, err == nil, err
}

func (r *Repo) Unassign(ctx context.Context, tripID, driverID string, after func() error) (Trip, bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Trip{}, false, err
	}
	defer tx.Rollback(ctx)
	t, err := scanTrip(tx.QueryRow(ctx, `UPDATE trips SET status = 'open', driver_id = '', driver_name = '', car = '', plate = '',
			steps = array_append(steps, 'open'), updated_at = now()
		WHERE id = $1 AND driver_id = $2 AND status = 'accepted' RETURNING `+tripColumns, tripID, driverID))
	if platform.IsNoRows(err) {
		return Trip{}, false, nil
	}
	if err != nil {
		return Trip{}, false, err
	}
	if err = after(); err != nil {
		return Trip{}, false, err
	}
	return t, true, tx.Commit(ctx)
}

func (r *Repo) Rate(ctx context.Context, tripID, riderID string, stars int) (Trip, bool, error) {
	t, err := scanTrip(r.db.QueryRow(ctx, `UPDATE trips SET stars = $3, rated = true, updated_at = now()
		WHERE id = $1 AND rider_id = $2 AND status = 'done' AND NOT rated RETURNING `+tripColumns, tripID, riderID, stars))
	if platform.IsNoRows(err) {
		return Trip{}, false, nil
	}
	return t, err == nil, err
}

func (r *Repo) ForRider(ctx context.Context, riderID string) ([]Trip, error) {
	rows, err := r.db.Query(ctx, "SELECT "+tripColumns+" FROM trips WHERE rider_id = $1 ORDER BY created_at DESC, id LIMIT 200", riderID)
	if err != nil {
		return nil, err
	}
	return collect(rows)
}

func (r *Repo) ForDriver(ctx context.Context, driverID string) ([]Trip, error) {
	rows, err := r.db.Query(ctx, "SELECT "+tripColumns+" FROM trips WHERE driver_id = $1 ORDER BY created_at DESC, id LIMIT 200", driverID)
	if err != nil {
		return nil, err
	}
	return collect(rows)
}

func (r *Repo) Desk(ctx context.Context, driverID string) (Desk, error) {
	var d Desk
	err := r.db.QueryRow(ctx, `SELECT
			count(*) FILTER (WHERE status = 'done'),
			COALESCE(sum(fare) FILTER (WHERE status = 'done'), 0),
			count(*) FILTER (WHERE status IN ('accepted', 'arrived', 'riding'))
		FROM trips WHERE driver_id = $1`, driverID).Scan(&d.Done, &d.Earned, &d.Active)
	return d, err
}

func (r *Repo) Queue(ctx context.Context, t Trip) (int, error) {
	var place int
	err := r.db.QueryRow(ctx, `SELECT count(*) FROM trips WHERE status = 'open' AND from_area = $1
		AND (created_at, id) <= ($2, $3)`, t.From, t.CreatedAt, t.ID).Scan(&place)
	return place, err
}

func (r *Repo) Score(ctx context.Context, driverID string) (int, error) {
	var score int
	err := r.db.QueryRow(ctx, "SELECT COALESCE(round(avg(stars))::int, 0) FROM trips WHERE driver_id = $1 AND rated", driverID).Scan(&score)
	return score, err
}

func (r *Repo) Waiting(ctx context.Context, olderThan time.Duration, limit int) ([]Trip, error) {
	rows, err := r.db.Query(ctx, `SELECT `+tripColumns+` FROM trips WHERE status = 'open'
		AND created_at < now() - ($1 * interval '1 second') ORDER BY created_at, id LIMIT $2`, olderThan.Seconds(), limit)
	if err != nil {
		return nil, err
	}
	return collect(rows)
}
