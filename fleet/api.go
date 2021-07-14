package fleet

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
	rt.POST("/api/riders", a.addRider)
	rt.POST("/api/riders/block", a.block)
	rt.POST("/api/drivers", a.addDriver)
	rt.POST("/api/drivers/online", a.online)
	rt.POST("/api/drivers/area", a.area)
	rt.POST("/api/shifts/start", a.startShift)
	rt.POST("/api/shifts/end", a.endShift)
	rt.GET("/api/shifts", a.shifts)
	rt.GET("/internal/rider", a.rider)
	rt.GET("/internal/driver", a.driver)
	rt.GET("/internal/drivers", a.drivers)
	rt.GET("/internal/supply", a.supply)
	rt.POST("/internal/strikes", a.strike)
}

func (a *API) addRider(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Name string `json:"name"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	rider, err := a.svc.AddRider(r.Context(), body.Name)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, rider)
	return nil
}

func (a *API) block(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		ID      string `json:"id"`
		Blocked bool   `json:"blocked"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	rider, err := a.svc.BlockRider(r.Context(), body.ID, body.Blocked)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, rider)
	return nil
}

func (a *API) addDriver(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Name  string `json:"name"`
		Car   string `json:"car"`
		Plate string `json:"plate"`
		Area  string `json:"area"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	driver, err := a.svc.AddDriver(r.Context(), body.Name, body.Car, body.Plate, body.Area)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, driver)
	return nil
}

func (a *API) online(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		ID     string `json:"id"`
		Online bool   `json:"online"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	driver, err := a.svc.SetOnline(r.Context(), body.ID, body.Online)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, driver)
	return nil
}

func (a *API) area(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		ID   string `json:"id"`
		Area string `json:"area"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	driver, err := a.svc.SetArea(r.Context(), body.ID, body.Area)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, driver)
	return nil
}

func (a *API) startShift(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		DriverID string `json:"driverId"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	shift, err := a.svc.StartShift(r.Context(), body.DriverID)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, shift)
	return nil
}

func (a *API) endShift(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		DriverID string `json:"driverId"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	shift, err := a.svc.EndShift(r.Context(), body.DriverID)
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, shift)
	return nil
}

func (a *API) shifts(w http.ResponseWriter, r *http.Request) error {
	rows, err := a.svc.Shifts(r.Context(), r.URL.Query().Get("driver"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]interface{}{"shifts": rows})
	return nil
}

func (a *API) rider(w http.ResponseWriter, r *http.Request) error {
	rider, err := a.svc.Rider(r.Context(), r.URL.Query().Get("id"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, rider)
	return nil
}

func (a *API) driver(w http.ResponseWriter, r *http.Request) error {
	driver, err := a.svc.Driver(r.Context(), r.URL.Query().Get("id"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, driver)
	return nil
}

func (a *API) drivers(w http.ResponseWriter, r *http.Request) error {
	rows, err := a.svc.Online(r.Context(), r.URL.Query().Get("area"))
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]interface{}{"drivers": rows})
	return nil
}

func (a *API) supply(w http.ResponseWriter, r *http.Request) error {
	supply, err := a.svc.Supply(r.Context())
	if err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]interface{}{"areas": supply})
	return nil
}

func (a *API) strike(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		DriverID string `json:"driverId"`
		TripID   string `json:"tripId"`
	}
	if err := platform.Decode(w, r, &body); err != nil {
		return err
	}
	if body.TripID == "" {
		return platform.Bad("missing trip")
	}
	if err := a.svc.Strike(r.Context(), body.DriverID, body.TripID); err != nil {
		return err
	}
	platform.JSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}
