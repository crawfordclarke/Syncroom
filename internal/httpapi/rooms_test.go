package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// exercise a room endpoint without a network listener
func roomRequest(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

// check creation, lookup and isolation between routers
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

// reject malformed requests and blank room names
func TestInvalidRoom(t *testing.T) {
	for _, body := range []string{"", "{", "{}", `{"name":42}`, `{"name":"  "}`, `{"name":"ok"} {}`} {
		w := roomRequest(Routes(), "POST", "/rooms", body)
		if w.Code != 400 || w.Header().Get("Content-Type") != "application/json" || !json.Valid(w.Body.Bytes()) {
			t.Errorf("%q: %d %s", body, w.Code, w.Body)
		}
	}
}

// check that concurrent requests get distinct room ids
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

// reuse the same hub across repeated acquisitions
func TestGetOrCreateHubReusesHub(t *testing.T) {
	// arrange

	store := roomStore{
		rooms: make(map[string]room),
	}

	r := store.create("Test Room")

	// act

	hub1, ok1 := store.getOrCreateHub(r.ID)
	hub2, ok2 := store.getOrCreateHub(r.ID)
	defer store.releaseHub(r.ID)
	defer store.releaseHub(r.ID)

	// assert

	if !ok1 || !ok2 {
		t.Fatal("Expected both hub lookups to succeed")
	}

	if hub1 == nil || hub2 == nil {
		t.Fatal("Expected non-nil hubs")
	}

	if hub1 != hub2 {
		t.Fatal("Expected both lookups to return the same hub")
	}
}

// avoid creating a hub for a missing room
func TestGetOrCreateHubMissingRoom(t *testing.T) {
	store := roomStore{rooms: make(map[string]room)}
	if h, ok := store.getOrCreateHub("missing"); ok || h != nil {
		t.Fatalf("missing room returned (%p, %t), want (nil, false)", h, ok)
	}
}

// keep rooms with identical names independent
func TestGetOrCreateHubSeparateRooms(t *testing.T) {
	store := roomStore{rooms: make(map[string]room)}
	a, b := store.create("Studio"), store.create("Studio")
	first, okA := store.getOrCreateHub(a.ID)
	second, okB := store.getOrCreateHub(b.ID)
	defer store.releaseHub(a.ID)
	defer store.releaseHub(b.ID)
	if !okA || !okB || first == nil || second == nil || first == second {
		t.Fatalf("expected distinct hubs, got %p and %p", first, second)
	}
}

// check that concurrent callers share one hub
func TestGetOrCreateHubConcurrent(t *testing.T) {
	store := roomStore{rooms: make(map[string]room)}
	r := store.create("Studio")
	const n = 32
	start := make(chan struct{})
	results := make(chan *hub, n)
	for range n {
		go func() {
			<-start
			h, ok := store.getOrCreateHub(r.ID)
			if !ok {
				t.Error("existing room not found")
			}
			results <- h
		}()
	}
	close(start)

	first := <-results
	if first == nil {
		t.Error("first lookup returned nil")
	}
	for range n - 1 {
		if got := <-results; got != first {
			t.Errorf("got hub %p, want %p", got, first)
		}
	}
	if got := store.rooms[r.ID].connections; got != n {
		t.Errorf("got %d references, want %d", got, n)
	}
	for range n {
		store.releaseHub(r.ID)
	}
}

// verify final cleanup and fresh hub creation on rejoin
func TestReleaseHubLifecycle(t *testing.T) {
	store := roomStore{rooms: make(map[string]room)}
	r := store.create("Studio")
	store.releaseHub("missing")
	store.releaseHub(r.ID)
	h, ok := store.getOrCreateHub(r.ID)
	if !ok || h == nil {
		t.Fatal("first acquisition failed")
	}
	if other, ok := store.getOrCreateHub(r.ID); !ok || other != h {
		t.Fatal("second acquisition failed")
	}
	store.releaseHub(r.ID)
	if got := store.rooms[r.ID]; got.connections != 1 || got.hub != h || got.cancel == nil {
		t.Fatal("first release should keep the shared hub alive")
	}

	// a registered outbox closes when the hub processes cancellation
	c := &client{outbox: make(chan []byte, 1)}
	select {
	case h.register <- c:
	case <-time.After(time.Second):
		t.Fatal("hub stopped accepting clients too early")
	}
	expectSnapshot(t, c, "p1")
	store.releaseHub(r.ID)
	select {
	case _, open := <-c.outbox:
		if open {
			t.Fatal("expected closed outbox")
		}
	case <-time.After(time.Second):
		t.Fatal("hub did not close its outbox after final release")
	}
	store.releaseHub(r.ID)
	if got, ok := store.rooms[r.ID]; !ok || got.connections != 0 || got.hub != nil || got.cancel != nil {
		t.Fatal("expected an idle room after final and repeated release")
	}
	fresh, ok := store.getOrCreateHub(r.ID)
	defer store.releaseHub(r.ID)
	if !ok || fresh == nil || fresh == h {
		t.Fatal("rejoining should create a fresh hub")
	}
}
