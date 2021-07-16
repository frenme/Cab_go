package rides

import (
	"context"
	"net/http"

	"taxi/platform"
	"taxi/zone"
)

type API struct {
	svc *Service
}

func NewAPI(svc *Service) *API {
	return &API{svc: svc}
}

func (a *API) Register(rt *platform.Router) {
	rt.GET("/api/areas", a.areas)
	rt.GET("/api/fare", a.fare)
	rt.GET("/api/board", a.board)
	rt.GET("/api/desk", a.desk)
	rt.GET("/api/trips", a.list)
	rt.POST("/api/trips", a.book)
	rt.POST("/api/book", a.book)
	rt.POST("/api/trips/accept", a.driverMove(a.svc.Accept))
	rt.POST("/api/trips/arrive", a.driverMove(a.svc.Arrive))
	rt.POST("/api/trips/start", a.driverMove(a.svc.Start))
	rt.POST("/api/trips/finish", a.driverMove(a.svc.Finish))
	rt.POST("/api/trips/drop", a.driverMove(a.svc.Drop))
	rt.POST("/api/trips/cancel", a.cancel)
	rt.GET("/api/trips/queue", a.queue)
	rt.POST("/api/ratings", a.rate)
	rt.GET("/api/score", a.score)
	rt.GET("/internal/trip", a.trip)
	rt.GET("/internal/driver-busy", a.busy)
	rt.GET("/internal/rider-out", a.out)
}

func (a *API) areas(w http.ResponseWriter, r *http.Request) error {
	platform.JSON(w, http.StatusOK, map[string]interface{}{"areas": zone.Areas})
	return nil
}

func (a *API) fare(w http.ResponseWriter, r *http.Request) error {
	fare, err := Quote(r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]int{"fare": fare})
	return nil
}

func (a *API) board(w http.ResponseWriter, r *http.Request) error {
	rows, err := a.svc.Board(r.Context())
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]interface{}{"areas": rows})
	return nil
}

func (a *API) desk(w http.ResponseWriter, r *http.Request) error {
	desk, err := a.svc.Desk(r.Context(), r.URL.Query().Get("driver"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, desk)
	return nil
}

func (a *API) list(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	var rows []Trip
	var err error
	switch {
	case query.Get("rider") != "":
		rows, err = a.svc.ForRider(r.Context(), query.Get("rider"))
	case query.Get("driver") != "":
		rows, err = a.svc.ForDriver(r.Context(), query.Get("driver"))
	default:
		return platform.Bad("missing rider")
	}
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]interface{}{"trips": rows})
	return nil
}

func (a *API) book(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		RiderID string `json:"riderId"`
		From    string `json:"from"`
		To      string `json:"to"`
		Note    string `json:"note"`
		Code    string `json:"code"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	trip, err := a.svc.Book(r.Context(), body.RiderID, body.From, body.To, body.Note, body.Code)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, trip)
	return nil
}

func (a *API) driverMove(fn func(ctx context.Context, tripID, driverID string) (Trip, error)) platform.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			TripID   string `json:"tripId"`
			DriverID string `json:"driverId"`
		}
		if err := platform.Decode(w, r, &body); err != nil {
			return err
		}
		trip, err := fn(r.Context(), body.TripID, body.DriverID)
		if err != nil {
			return err
		}
		platform.JSON(w, http.StatusOK, trip)
		return nil
	}
}

func (a *API) cancel(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		TripID  string `json:"tripId"`
		RiderID string `json:"riderId"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	trip, err := a.svc.Cancel(r.Context(), body.TripID, body.RiderID)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, trip)
	return nil
}

func (a *API) queue(w http.ResponseWriter, r *http.Request) error {
	place, err := a.svc.Queue(r.Context(), r.URL.Query().Get("trip"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]int{"place": place})
	return nil
}

func (a *API) rate(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		TripID  string `json:"tripId"`
		RiderID string `json:"riderId"`
		Stars   int    `json:"stars"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	trip, err := a.svc.Rate(r.Context(), body.TripID, body.RiderID, body.Stars)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, trip)
	return nil
}

func (a *API) score(w http.ResponseWriter, r *http.Request) error {
	score, err := a.svc.Score(r.Context(), r.URL.Query().Get("driver"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]int{"score": score})
	return nil
}

func (a *API) trip(w http.ResponseWriter, r *http.Request) error {
	trip, err := a.svc.Trip(r.Context(), r.URL.Query().Get("id"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, trip)
	return nil
}

func (a *API) busy(w http.ResponseWriter, r *http.Request) error {
	busy, err := a.svc.DriverBusy(r.Context(), r.URL.Query().Get("id"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]bool{"busy": busy})
	return nil
}

func (a *API) out(w http.ResponseWriter, r *http.Request) error {
	out, err := a.svc.RiderOut(r.Context(), r.URL.Query().Get("id"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]bool{"out": out})
	return nil
}
