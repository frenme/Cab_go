package care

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

func (r *Repo) AddComplaint(ctx context.Context, c Complaint) (Complaint, error) {
	c.ID = platform.NewID()
	c.Status = "open"
	err := r.db.QueryRow(ctx, `INSERT INTO complaints (id, trip_id, rider_id, driver_id, body) VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at`, c.ID, c.TripID, c.RiderID, c.DriverID, c.Text).Scan(&c.CreatedAt)
	if platform.IsUnique(err, "") {
		return Complaint{}, platform.Conflict("already filed")
	}
	return c, err
}

func (r *Repo) Complaint(ctx context.Context, id string) (Complaint, error) {
	var c Complaint
	err := r.db.QueryRow(ctx, `SELECT id, trip_id, rider_id, driver_id, body, status, created_at FROM complaints WHERE id = $1`, id).
		Scan(&c.ID, &c.TripID, &c.RiderID, &c.DriverID, &c.Text, &c.Status, &c.CreatedAt)
	if platform.IsNoRows(err) {
		return Complaint{}, platform.NotFound("missing complaint")
	}
	return c, err
}

func (r *Repo) CloseComplaint(ctx context.Context, id, driverID string) (Complaint, bool, error) {
	var c Complaint
	err := r.db.QueryRow(ctx, `UPDATE complaints SET status = 'closed' WHERE id = $1 AND driver_id = $2 AND status = 'open'
		RETURNING id, trip_id, rider_id, driver_id, body, status, created_at`, id, driverID).
		Scan(&c.ID, &c.TripID, &c.RiderID, &c.DriverID, &c.Text, &c.Status, &c.CreatedAt)
	if platform.IsNoRows(err) {
		return Complaint{}, false, nil
	}
	return c, err == nil, err
}

func (r *Repo) ComplaintsFor(ctx context.Context, driverID string) ([]Complaint, error) {
	rows, err := r.db.Query(ctx, `SELECT id, trip_id, rider_id, driver_id, body, status, created_at FROM complaints
		WHERE driver_id = $1 ORDER BY created_at DESC, id LIMIT 200`, driverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Complaint{}
	for rows.Next() {
		var c Complaint
		if err = rows.Scan(&c.ID, &c.TripID, &c.RiderID, &c.DriverID, &c.Text, &c.Status, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repo) AddLost(ctx context.Context, l LostItem) (LostItem, error) {
	l.ID = platform.NewID()
	l.Status = "open"
	err := r.db.QueryRow(ctx, `INSERT INTO lost_items (id, trip_id, rider_id, driver_id, item) VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at`, l.ID, l.TripID, l.RiderID, l.DriverID, l.Item).Scan(&l.CreatedAt)
	if platform.IsUnique(err, "") {
		return LostItem{}, platform.Conflict("already filed")
	}
	return l, err
}

func (r *Repo) Lost(ctx context.Context, id string) (LostItem, error) {
	var l LostItem
	err := r.db.QueryRow(ctx, `SELECT id, trip_id, rider_id, driver_id, item, status, created_at FROM lost_items WHERE id = $1`, id).
		Scan(&l.ID, &l.TripID, &l.RiderID, &l.DriverID, &l.Item, &l.Status, &l.CreatedAt)
	if platform.IsNoRows(err) {
		return LostItem{}, platform.NotFound("missing item")
	}
	return l, err
}

func (r *Repo) MoveLost(ctx context.Context, id, owner, from, to string, byDriver bool) (LostItem, bool, error) {
	column := "rider_id"
	if byDriver {
		column = "driver_id"
	}
	var l LostItem
	err := r.db.QueryRow(ctx, `UPDATE lost_items SET status = $4 WHERE id = $1 AND `+column+` = $2 AND status = $3
		RETURNING id, trip_id, rider_id, driver_id, item, status, created_at`, id, owner, from, to).
		Scan(&l.ID, &l.TripID, &l.RiderID, &l.DriverID, &l.Item, &l.Status, &l.CreatedAt)
	if platform.IsNoRows(err) {
		return LostItem{}, false, nil
	}
	return l, err == nil, err
}

func (r *Repo) LostFor(ctx context.Context, riderID string) ([]LostItem, error) {
	rows, err := r.db.Query(ctx, `SELECT id, trip_id, rider_id, driver_id, item, status, created_at FROM lost_items
		WHERE rider_id = $1 ORDER BY created_at DESC, id LIMIT 200`, riderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LostItem{}
	for rows.Next() {
		var l LostItem
		if err = rows.Scan(&l.ID, &l.TripID, &l.RiderID, &l.DriverID, &l.Item, &l.Status, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
