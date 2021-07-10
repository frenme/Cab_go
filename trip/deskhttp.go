package trip

import "net/http"

func (a *App) more(mux *http.ServeMux) {
	mux.HandleFunc("/api/shifts/start", a.shiftStart)
	mux.HandleFunc("/api/shifts/end", a.shiftEnd)
	mux.HandleFunc("/api/shifts", a.shifts)
	mux.HandleFunc("/api/book", a.book)
	mux.HandleFunc("/api/promos", a.promos)
	mux.HandleFunc("/api/receipts", a.receipts)
	mux.HandleFunc("/api/payout", a.payout)
	mux.HandleFunc("/api/ratings", a.ratings)
	mux.HandleFunc("/api/score", a.score)
	mux.HandleFunc("/api/complaints/close", a.complaintClose)
	mux.HandleFunc("/api/complaints", a.complaints)
	mux.HandleFunc("/api/lost/found", a.lostFound)
	mux.HandleFunc("/api/lost/back", a.lostBack)
	mux.HandleFunc("/api/lost", a.lost)
	mux.HandleFunc("/api/riders/block", a.block)
	mux.HandleFunc("/api/trips/drop", a.drop)
	mux.HandleFunc("/api/trips/queue", a.queue)
}

func (a *App) shiftStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		DriverID string `json:"driverId"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	shift, err := a.store.StartShift(body.DriverID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, shift)
}

func (a *App) shiftEnd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		DriverID string `json:"driverId"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	shift, err := a.store.EndShift(body.DriverID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, shift)
}

func (a *App) shifts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	rows, err := a.store.ShiftsFor(r.URL.Query().Get("driver"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"shifts": rows})
}

func (a *App) book(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		RiderID string `json:"riderId"`
		From    string `json:"from"`
		To      string `json:"to"`
		Note    string `json:"note"`
		Code    string `json:"code"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	trip, err := a.store.Book(body.RiderID, body.From, body.To, body.Note, body.Code)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, trip)
}

func (a *App) promos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		Code string `json:"code"`
		Off  int    `json:"off"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	promo, err := a.store.AddPromo(body.Code, body.Off)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, promo)
}

func (a *App) receipts(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		rows, err := a.store.ReceiptsFor(r.URL.Query().Get("driver"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"receipts": rows})
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		TripID  string `json:"tripId"`
		RiderID string `json:"riderId"`
		Method  string `json:"method"`
		Tip     int    `json:"tip"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	receipt, err := a.store.Pay(body.TripID, body.RiderID, body.Method, body.Tip)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

func (a *App) payout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	sum, err := a.store.Payout(r.URL.Query().Get("driver"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"payout": sum})
}

func (a *App) ratings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		TripID  string `json:"tripId"`
		RiderID string `json:"riderId"`
		Stars   int    `json:"stars"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	trip, err := a.store.Rate(body.TripID, body.RiderID, body.Stars)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, trip)
}

func (a *App) score(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	score, err := a.store.Score(r.URL.Query().Get("driver"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"score": score})
}

func (a *App) complaints(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		rows, err := a.store.ComplaintsFor(r.URL.Query().Get("driver"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"complaints": rows})
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		TripID  string `json:"tripId"`
		RiderID string `json:"riderId"`
		Text    string `json:"text"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	row, err := a.store.Complain(body.TripID, body.RiderID, body.Text)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (a *App) complaintClose(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		ID       string `json:"id"`
		DriverID string `json:"driverId"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	row, err := a.store.CloseComplaint(body.ID, body.DriverID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (a *App) lost(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		rows, err := a.store.LostFor(r.URL.Query().Get("rider"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"lost": rows})
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		TripID  string `json:"tripId"`
		RiderID string `json:"riderId"`
		Item    string `json:"item"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	row, err := a.store.ReportLost(body.TripID, body.RiderID, body.Item)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (a *App) lostFound(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		ID       string `json:"id"`
		DriverID string `json:"driverId"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	row, err := a.store.MarkFound(body.ID, body.DriverID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (a *App) lostBack(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		ID      string `json:"id"`
		RiderID string `json:"riderId"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	row, err := a.store.MarkBack(body.ID, body.RiderID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (a *App) block(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		ID      string `json:"id"`
		Blocked bool   `json:"blocked"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	rider, err := a.store.BlockRider(body.ID, body.Blocked)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rider)
}

func (a *App) drop(w http.ResponseWriter, r *http.Request) {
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
	trip, err := a.store.Drop(body.TripID, body.DriverID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, trip)
}

func (a *App) queue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	place, err := a.store.Queue(r.URL.Query().Get("trip"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"place": place})
}
