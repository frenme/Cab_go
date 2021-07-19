package care

import (
	"net/http"

	"taxi/platform"
)

type API struct {
	svc *Service
}

func NewAPI(svc *Service) *API {
	return &API{svc: svc}
}

func (a *API) Register(rt *platform.Router) {
	rt.POST("/api/complaints", a.complain)
	rt.GET("/api/complaints", a.complaints)
	rt.POST("/api/complaints/close", a.closeComplaint)
	rt.POST("/api/lost", a.reportLost)
	rt.GET("/api/lost", a.lost)
	rt.POST("/api/lost/found", a.found)
	rt.POST("/api/lost/back", a.back)
}

func (a *API) complain(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		TripID  string `json:"tripId"`
		RiderID string `json:"riderId"`
		Text    string `json:"text"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	row, err := a.svc.Complain(r.Context(), body.TripID, body.RiderID, body.Text)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, row)
	return nil
}

func (a *API) complaints(w http.ResponseWriter, r *http.Request) error {
	rows, err := a.svc.Complaints(r.Context(), r.URL.Query().Get("driver"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]interface{}{"complaints": rows})
	return nil
}

func (a *API) closeComplaint(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		ID       string `json:"id"`
		DriverID string `json:"driverId"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	row, err := a.svc.CloseComplaint(r.Context(), body.ID, body.DriverID)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, row)
	return nil
}

func (a *API) reportLost(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		TripID  string `json:"tripId"`
		RiderID string `json:"riderId"`
		Item    string `json:"item"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	row, err := a.svc.ReportLost(r.Context(), body.TripID, body.RiderID, body.Item)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, row)
	return nil
}

func (a *API) lost(w http.ResponseWriter, r *http.Request) error {
	rows, err := a.svc.Lost(r.Context(), r.URL.Query().Get("rider"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]interface{}{"lost": rows})
	return nil
}

func (a *API) found(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		ID       string `json:"id"`
		DriverID string `json:"driverId"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	row, err := a.svc.MarkFound(r.Context(), body.ID, body.DriverID)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, row)
	return nil
}

func (a *API) back(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		ID      string `json:"id"`
		RiderID string `json:"riderId"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	row, err := a.svc.MarkBack(r.Context(), body.ID, body.RiderID)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, row)
	return nil
}
