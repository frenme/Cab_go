package trip

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func postDesk(t *testing.T, app *App, path, raw string) (int, map[string]interface{}) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(raw))
	rec := httptest.NewRecorder()
	app.Handler().ServeHTTP(rec, req)
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err, rec.Body.String())
	}
	return rec.Code, body
}

func TestDeskRoutes(t *testing.T) {
	dir := t.TempDir()
	app := New(filepath.Join(dir, "trips.json"), dir)
	code, rider := postDesk(t, app, "/api/riders", `{"name":"Ada"}`)
	if code != 200 {
		t.Fatal(rider)
	}
	code, driver := postDesk(t, app, "/api/drivers", `{"name":"Bob","car":"Skoda","plate":"AA 100","area":"Center"}`)
	if code != 200 {
		t.Fatal(driver)
	}
	code, shift := postDesk(t, app, "/api/shifts/start", `{"driverId":"`+driver["id"].(string)+`"}`)
	if code != 200 || shift["end"] != "" {
		t.Fatal(code, shift)
	}
	code, trip := postDesk(t, app, "/api/book", `{"riderId":"`+rider["id"].(string)+`","from":"Center","to":"Airport"}`)
	if code != 200 || trip["fare"].(float64) != 22 {
		t.Fatal(code, trip)
	}
	code, promo := postDesk(t, app, "/api/promos", `{"code":"x","off":2}`)
	if code != 400 || promo["error"] != "bad code" {
		t.Fatal(code, promo)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/trips/queue?trip="+trip["id"].(string), nil)
	rec := httptest.NewRecorder()
	app.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"place":1`) {
		t.Fatal(rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/shifts/start", nil)
	rec = httptest.NewRecorder()
	app.Handler().ServeHTTP(rec, req)
	if rec.Code != 405 {
		t.Fatal(rec.Code)
	}
}
