package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func roomRequest(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

func TestRoomLifecycle(t *testing.T) {
	h := Routes()
	w := roomRequest(h, "POST", "/rooms", `{"name":" Studio "}`)
	if w.Code != 201 || w.Header().Get("Location") != "/rooms/r1" || w.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("create: %v %s", w.Result(), w.Body)
	}
	get := roomRequest(h, "GET", "/rooms/r1", "")
	var room struct{ ID, Name string }
	if get.Code != 200 || get.Body.String() != w.Body.String() || json.Unmarshal(get.Body.Bytes(), &room) != nil || room.ID != "r1" || room.Name != "Studio" {
		t.Fatalf("fetch: %d %s", get.Code, get.Body)
	}
	missing := roomRequest(Routes(), "GET", "/rooms/r1", "")
	if missing.Code != 404 || strings.TrimSpace(missing.Body.String()) != `{"error":"room_not_found"}` {
		t.Fatalf("fresh router: %d %s", missing.Code, missing.Body)
	}
	if got := roomRequest(h, "DELETE", "/rooms/r1", "").Code; got != 405 {
		t.Fatal(got)
	}
}

func TestInvalidRoom(t *testing.T) {
	for _, body := range []string{"", "{", "{}", `{"name":42}`, `{"name":"  "}`, `{"name":"ok"} {}`} {
		w := roomRequest(Routes(), "POST", "/rooms", body)
		if w.Code != 400 || w.Header().Get("Content-Type") != "application/json" || !json.Valid(w.Body.Bytes()) {
			t.Errorf("%q: %d %s", body, w.Code, w.Body)
		}
	}
}

func TestConcurrentRooms(t *testing.T) {
	h := Routes()
	const n = 32
	paths := make(chan string, n)
	for i := 0; i < n; i++ {
		go func() {
			w := roomRequest(h, "POST", "/rooms", `{"name":"Jam"}`)
			path := w.Header().Get("Location")
			if w.Code != 201 || path == "" || roomRequest(h, "GET", path, "").Code != 200 {
				t.Errorf("create or fetch failed: %d %q", w.Code, path)
			}
			paths <- path
		}()
	}
	seen := map[string]bool{}
	for i := 0; i < n; i++ {
		path := <-paths
		if seen[path] {
			t.Fatalf("duplicate %q", path)
		}
		seen[path] = true
	}
}
