package trip

import (
	"encoding/json"
	"net/http"
)

type App struct {
	store *Store
	page  string
}

func New(path, page string) *App {
	return &App{store: Open(path), page: page}
}

func (a *App) Listen(addr string) error {
	server := &http.Server{Addr: addr, Handler: a.Handler()}
	return server.ListenAndServe()
}

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/areas", a.areas)
	mux.HandleFunc("/api/board", a.board)
	mux.HandleFunc("/api/fare", a.fare)
	mux.HandleFunc("/api/desk", a.desk)
	mux.HandleFunc("/api/riders", a.riders)
	mux.HandleFunc("/api/drivers", a.drivers)
	mux.HandleFunc("/api/drivers/online", a.online)
	mux.HandleFunc("/api/drivers/area", a.area)
	mux.HandleFunc("/api/trips", a.trips)
	mux.HandleFunc("/api/trips/accept", a.accept)
	mux.HandleFunc("/api/trips/arrive", a.arrive)
	mux.HandleFunc("/api/trips/start", a.start)
	mux.HandleFunc("/api/trips/finish", a.finish)
	mux.HandleFunc("/api/trips/cancel", a.cancel)
	a.more(mux)
	mux.Handle("/", http.FileServer(http.Dir(a.page)))
	return mux
}

func (a *App) areas(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"areas": Areas})
}

func (a *App) board(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"areas": a.store.Board()})
}

func (a *App) desk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	desk, err := a.store.Desk(r.URL.Query().Get("driver"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, desk)
}

func (a *App) fare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	fare, err := Quote(r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"fare": fare})
}

func (a *App) riders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	rider, err := a.store.AddRider(body.Name)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rider)
}

func (a *App) drivers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		Name  string `json:"name"`
		Car   string `json:"car"`
		Plate string `json:"plate"`
		Area  string `json:"area"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	driver, err := a.store.AddDriver(body.Name, body.Car, body.Plate, body.Area)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, driver)
}

func (a *App) area(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		ID   string `json:"id"`
		Area string `json:"area"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	driver, err := a.store.SetArea(body.ID, body.Area)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, driver)
}

func (a *App) online(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		ID     string `json:"id"`
		Online bool   `json:"online"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	driver, err := a.store.SetOnline(body.ID, body.Online)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, driver)
}

func (a *App) trips(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		query := r.URL.Query()
		if query.Get("rider") != "" {
			rows, err := a.store.TripsForRider(query.Get("rider"))
			if err != nil {
				writeErr(w, http.StatusBadRequest, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]interface{}{"trips": rows})
			return
		}
		if query.Get("driver") != "" {
			rows, err := a.store.TripsForDriver(query.Get("driver"))
			if err != nil {
				writeErr(w, http.StatusBadRequest, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]interface{}{"trips": rows})
			return
		}
		writeErr(w, http.StatusBadRequest, "missing rider")
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		RiderID string `json:"riderId"`
		From    string `json:"from"`
		To      string `json:"to"`
		Note    string `json:"note"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	trip, err := a.store.AddTrip(body.RiderID, body.From, body.To, body.Note)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, trip)
}

func (a *App) accept(w http.ResponseWriter, r *http.Request) {
	a.driverTrip(w, r, a.store.Accept)
}

func (a *App) arrive(w http.ResponseWriter, r *http.Request) {
	a.driverTrip(w, r, a.store.Arrive)
}

func (a *App) start(w http.ResponseWriter, r *http.Request) {
	a.driverTrip(w, r, a.store.Start)
}

func (a *App) driverTrip(w http.ResponseWriter, r *http.Request, fn func(string, string) (Trip, error)) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		TripID   string `json:"tripId"`
		DriverID string `json:"driverId"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	trip, err := fn(body.TripID, body.DriverID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, trip)
}

func (a *App) cancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		TripID  string `json:"tripId"`
		RiderID string `json:"riderId"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	trip, err := a.store.Cancel(body.TripID, body.RiderID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, trip)
}

func (a *App) finish(w http.ResponseWriter, r *http.Request) {
	a.driverTrip(w, r, a.store.Finish)
}

func readJSON(w http.ResponseWriter, r *http.Request, dest interface{}) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := json.NewDecoder(r.Body).Decode(dest); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json")
		return false
	}
	return true
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, code int, value interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(value)
}
