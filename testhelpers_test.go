package ripple

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

type fakeLogger struct {
	mu       sync.Mutex
	debugs   []string
	infos    []string
	warnings []string
	errs     []string
}

func (f *fakeLogger) Debug(message string, args ...any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.debugs = append(f.debugs, fmt.Sprintf(message, args...))
}

func (f *fakeLogger) Info(message string, args ...any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.infos = append(f.infos, fmt.Sprintf(message, args...))
}

func (f *fakeLogger) Warn(message string, args ...any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.warnings = append(f.warnings, fmt.Sprintf(message, args...))
}

func (f *fakeLogger) Error(message string, args ...any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.errs = append(f.errs, fmt.Sprintf(message, args...))
}

func (f *fakeLogger) warnCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.warnings)
}

func (f *fakeLogger) errorCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.errs)
}

type httpCall struct {
	Context HTTPAdapterContext
	Events  []Event
}

type fakeHTTP struct {
	mu        sync.Mutex
	statuses  []int
	errs      []error
	callCount int
	requests  []httpCall
	onSend    func(HTTPAdapterContext)
}

func (f *fakeHTTP) Send(_ context.Context, req HTTPAdapterContext) (*HTTPResponse, error) {
	f.mu.Lock()
	f.callCount++
	f.requests = append(f.requests, httpCall{Context: req, Events: req.Events})
	statuses := append([]int{}, f.statuses...)
	errs := append([]error{}, f.errs...)
	f.mu.Unlock()

	if f.onSend != nil {
		f.onSend(req)
	}

	if len(errs) > 0 {
		f.errs = f.errs[1:]
		return nil, errs[0]
	}
	status := 200
	if len(statuses) > 0 {
		status = statuses[0]
		f.mu.Lock()
		f.statuses = f.statuses[1:]
		f.mu.Unlock()
	}
	return &HTTPResponse{Status: status}, nil
}

func (f *fakeHTTP) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.callCount
}

func (f *fakeHTTP) sentEvents() []Event {
	f.mu.Lock()
	defer f.mu.Unlock()
	var events []Event
	for _, req := range f.requests {
		events = append(events, req.Events...)
	}
	return events
}

type fakeStorage struct {
	mu         sync.Mutex
	events     []Event
	initCalls  int
	saveCalls  int
	loadCalls  int
	clearCalls int
	closeCalls int
	initErr    error
	saveErr    error
	loadErr    error
	clearErr   error
	closeErr   error
	saves      [][]Event
}

func (f *fakeStorage) Init() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.initCalls++
	return f.initErr
}

func (f *fakeStorage) Save(events []Event) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.saveCalls++
	f.saves = append(f.saves, append([]Event{}, events...))
	if f.saveErr != nil {
		return f.saveErr
	}
	f.events = append([]Event{}, events...)
	return nil
}

func (f *fakeStorage) Load() ([]Event, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.loadCalls++
	if f.loadErr != nil {
		return nil, f.loadErr
	}
	return append([]Event{}, f.events...), nil
}

func (f *fakeStorage) Clear() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clearCalls++
	f.events = nil
	return f.clearErr
}

func (f *fakeStorage) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closeCalls++
	return f.closeErr
}

func (f *fakeStorage) counts() (initCount, saveCount, loadCount, clearCount, closeCount int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.initCalls, f.saveCalls, f.loadCalls, f.clearCalls, f.closeCalls
}

func newTestClient(t *testing.T, http HTTPAdapter, storage StorageAdapter, mutate ...func(*ClientConfig)) *Client {
	t.Helper()
	config := ClientConfig{
		APIKey:         "key",
		Endpoint:       "https://api.example.com/events",
		StorageAdapter: storage,
		LoggerAdapter:  &fakeLogger{},
	}
	if http != nil {
		config.HTTPAdapter = http
	}
	for _, fn := range mutate {
		if fn != nil {
			fn(&config)
		}
	}
	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client
}

func makeEvent(id string, issuedAt int64) Event {
	payload := map[string]any{"id": id}
	return Event{
		Name:        "test_event",
		Payload:     payload,
		IssuedAt:    issuedAt,
		AnonymousID: "anon",
		EventID:     id,
		SDK:         SdkInfo{Name: "ripple-go", Version: Version},
	}
}

func waitFor(t *testing.T, timeout time.Duration, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}
