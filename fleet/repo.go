package fleet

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

const driverColumns = `d.id, d.name, d.car, d.plate, d.area, d.online,
	(SELECT count(*) FROM strikes s WHERE s.driver_id = d.id AND s.at > now() - interval '24 hours')`

func scanDriver(row pgx.Row) (Driver, error) {
	var d Driver
	err := row.Scan(&d.ID, &d.Name, &d.Car, &d.Plate, &d.Area, &d.Online, &d.Strikes)
	return d, err
}

func (r *Repo) InsertRider(ctx context.Context, name string) (Rider, error) {
	rider := Rider{ID: platform.NewID(), Name: name}
	_, err := r.db.Exec(ctx, "INSERT INTO riders (id, name) VALUES ($1, $2)", rider.ID, rider.Name)
	return rider, err
}

func (r *Repo) Rider(ctx context.Context, id string) (Rider, error) {
	var rider Rider
	err := r.db.QueryRow(ctx, "SELECT id, name, blocked FROM riders WHERE id = $1", id).Scan(&rider.ID, &rider.Name, &rider.Blocked)
	if platform.IsNoRows(err) {
		return Rider{}, platform.NotFound("missing rider")
	}
	return rider, err
}

func (r *Repo) SetBlocked(ctx context.Context, id string, blocked bool) (Rider, error) {
	var rider Rider
	err := r.db.QueryRow(ctx, "UPDATE riders SET blocked = $2 WHERE id = $1 RETURNING id, name, blocked", id, blocked).
		Scan(&rider.ID, &rider.Name, &rider.Blocked)
	if platform.IsNoRows(err) {
		return Rider{}, platform.NotFound("missing rider")
	}
	return rider, err
}

func (r *Repo) InsertDriver(ctx context.Context, d Driver) (Driver, error) {
	d.ID = platform.NewID()
	_, err := r.db.Exec(ctx, "INSERT INTO drivers (id, name, car, plate, area) VALUES ($1, $2, $3, $4, $5)",
		d.ID, d.Name, d.Car, d.Plate, d.Area)
	return d, err
}

func (r *Repo) Driver(ctx context.Context, id string) (Driver, error) {
	d, err := scanDriver(r.db.QueryRow(ctx, "SELECT "+driverColumns+" FROM drivers d WHERE d.id = $1", id))
	if platform.IsNoRows(err) {
		return Driver{}, platform.NotFound("missing driver")
	}
	return d, err
}

func (r *Repo) SetOnline(ctx context.Context, id string, online bool) error {
	tag, err := r.db.Exec(ctx, "UPDATE drivers SET online = $2 WHERE id = $1", id, online)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return platform.NotFound("missing driver")
	}
	return nil
}

func (r *Repo) SetArea(ctx context.Context, id, area string) error {
	tag, err := r.db.Exec(ctx, "UPDATE drivers SET area = $2 WHERE id = $1", id, area)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return platform.NotFound("missing driver")
	}
	return nil
}

func (r *Repo) Online(ctx context.Context, area string) ([]Driver, error) {
	rows, err := r.db.Query(ctx, "SELECT "+driverColumns+" FROM drivers d WHERE d.online AND d.area = $1 ORDER BY d.created_at, d.id", area)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Driver{}
	for rows.Next() {
		d, err := scanDriver(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *Repo) Supply(ctx context.Context) (map[string]int, error) {
	rows, err := r.db.Query(ctx, "SELECT area, count(*) FROM drivers WHERE online GROUP BY area")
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

func (r *Repo) StartShift(ctx context.Context, driverID string) (Shift, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Shift{}, err
	}
	defer tx.Rollback(ctx)
	shift := Shift{ID: platform.NewID(), DriverID: driverID}
	err = tx.QueryRow(ctx, "INSERT INTO shifts (id, driver_id) VALUES ($1, $2) RETURNING started_at", shift.ID, driverID).Scan(&shift.Start)
	if platform.IsUnique(err, "shifts_one_open") {
		return Shift{}, platform.Conflict("already on")
	}
	if err != nil {
		return Shift{}, err
	}
	if _, err = tx.Exec(ctx, "UPDATE drivers SET online = true WHERE id = $1", driverID); err != nil {
		return Shift{}, err
	}
	return shift, tx.Commit(ctx)
}

func (r *Repo) EndShift(ctx context.Context, driverID string) (Shift, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Shift{}, err
	}
	defer tx.Rollback(ctx)
	var shift Shift
	err = tx.QueryRow(ctx, `UPDATE shifts SET ended_at = now(),
			minutes = LEAST(1080, GREATEST(0, (extract(epoch FROM now() - started_at) / 60)::int))
		WHERE driver_id = $1 AND ended_at IS NULL
		RETURNING id, driver_id, started_at, ended_at, minutes`, driverID).
		Scan(&shift.ID, &shift.DriverID, &shift.Start, &shift.End, &shift.Minutes)
	if platform.IsNoRows(err) {
		return Shift{}, platform.Conflict("not on")
	}
	if err != nil {
		return Shift{}, err
	}
	if _, err = tx.Exec(ctx, "UPDATE drivers SET online = false WHERE id = $1", driverID); err != nil {
		return Shift{}, err
	}
	return shift, tx.Commit(ctx)
}

func (r *Repo) Shifts(ctx context.Context, driverID string, limit int) ([]Shift, error) {
	rows, err := r.db.Query(ctx, `SELECT id, driver_id, started_at, ended_at, minutes FROM shifts
		WHERE driver_id = $1 ORDER BY started_at DESC LIMIT $2`, driverID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Shift{}
	for rows.Next() {
		var s Shift
		if err = rows.Scan(&s.ID, &s.DriverID, &s.Start, &s.End, &s.Minutes); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repo) AddStrike(ctx context.Context, driverID, tripID string, at time.Time) error {
	_, err := r.db.Exec(ctx, "INSERT INTO strikes (id, driver_id, trip_id, at) VALUES ($1, $2, $3, $4)",
		platform.NewID(), driverID, tripID, at)
	return err
}
