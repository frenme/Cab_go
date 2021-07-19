package billing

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
	rt.POST("/api/promos", a.addPromo)
	rt.POST("/api/receipts", a.pay)
	rt.GET("/api/receipts", a.receipts)
	rt.GET("/api/payout", a.payout)
	rt.POST("/internal/promos/redeem", a.redeem)
	rt.POST("/internal/promos/release", a.release)
}

func (a *API) addPromo(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Code    string `json:"code"`
		Off     int    `json:"off"`
		MaxUses int    `json:"maxUses"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	promo, err := a.svc.AddPromo(r.Context(), body.Code, body.Off, body.MaxUses)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, promo)
	return nil
}

func (a *API) pay(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		TripID  string `json:"tripId"`
		RiderID string `json:"riderId"`
		Method  string `json:"method"`
		Tip     int    `json:"tip"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	receipt, err := a.svc.Pay(r.Context(), body.TripID, body.RiderID, body.Method, body.Tip)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, receipt)
	return nil
}

func (a *API) receipts(w http.ResponseWriter, r *http.Request) error {
	rows, err := a.svc.Receipts(r.Context(), r.URL.Query().Get("driver"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]interface{}{"receipts": rows})
	return nil
}

func (a *API) payout(w http.ResponseWriter, r *http.Request) error {
	payout, err := a.svc.Payout(r.Context(), r.URL.Query().Get("driver"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, payout)
	return nil
}

func (a *API) redeem(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Code   string `json:"code"`
		TripID string `json:"tripId"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	off, err := a.svc.Redeem(r.Context(), body.Code, body.TripID)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]int{"off": off})
	return nil
}

func (a *API) release(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		TripID string `json:"tripId"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	if err := a.svc.Release(r.Context(), body.TripID); err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}
