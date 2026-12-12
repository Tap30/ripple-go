package ripple

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"sync"
	"time"
)

// Dispatcher manages event queuing, batching, flushing, and retry logic.
type Dispatcher struct {
	config       DispatcherConfig
	buffer       *Buffer[Event]
	httpClient   HTTPAdapter
	storage      StorageAdapter
	logger       LoggerAdapter
	flushMutex   *Mutex
	storageMutex *Mutex
	retryMu      sync.Mutex
	retryCancel  context.CancelFunc
	retryContext context.Context
	timerMu      sync.Mutex
	timer        *time.Timer
	disposedMu   sync.Mutex
	disposed     bool
}

var errFlushAborted = errors.New("flush aborted")

// NewDispatcher creates a Dispatcher. It validates that maxBufferSize is not
// smaller than the batch size.
func NewDispatcher(config DispatcherConfig, httpClient HTTPAdapter, storage StorageAdapter) (*Dispatcher, error) {
	if config.MaxBufferSize < config.MaxBatchSize {
		return nil, errors.New(
			"invalid configuration: maxBufferSize must be greater than or equal to batch size. " +
				"the batch size will never be reached and events will be dropped unnecessarily",
		)
	}

	config.Hooks = safeHooks(config.Hooks)

	buffer, err := NewBuffer[Event](config.MaxBufferSize)
	if err != nil {
		return nil, err
	}

	d := &Dispatcher{
		config:       config,
		buffer:       buffer,
		httpClient:   httpClient,
		storage:      storage,
		logger:       config.Logger,
		flushMutex:   NewMutex(),
		storageMutex: NewMutex(),
	}
	d.resetRetryContext()

	return d, nil
}

func (d *Dispatcher) resetRetryContext() {
	ctx, cancel := context.WithCancel(context.Background())
	d.retryMu.Lock()
	d.retryContext = ctx
	d.retryCancel = cancel
	d.retryMu.Unlock()
}

// Enqueue adds an event to the buffer, persists it, and flushes when the batch
// size is reached or schedules a one-shot flush otherwise.
func (d *Dispatcher) Enqueue(event Event) {
	if d.isDisposed() {
		d.logger.Warn("Cannot enqueue event: Dispatcher has been disposed")
		return
	}

	d.buffer.Enqueue(event)
	d.config.Hooks.OnEnqueue(EnqueueInfo{BufferSize: d.buffer.Size()})

	d.persistBuffer()

	if d.buffer.Size() >= d.config.MaxBatchSize {
		_ = d.Flush()
		return
	}
	d.scheduleFlush()
}

// Flush sends all queued events, dropping expired events and batching by count
// and payload size.
func (d *Dispatcher) Flush() error {
	return d.flushMutex.RunAtomic(func() error {
		d.stopTimer()

		if d.buffer.IsEmpty() {
			return nil
		}

		ttl := d.config.EventTTL
		now := time.Now().UnixMilli()
		if ttl <= 0 {
			now = 0
		}

		var totalEvents, totalBatches, dropped int
		var batch []Event
		var batchSize int

		for !d.buffer.IsEmpty() {
			event, _ := d.buffer.Dequeue()
			eventSize := serializedSize(event)

			if ttl > 0 && now-event.IssuedAt > ttl.Milliseconds() {
				dropped++
				continue
			}

			if len(batch) > 0 && (len(batch) >= d.config.MaxBatchSize || batchSize+eventSize > d.config.MaxPayloadSize) {
				totalEvents += len(batch)
				totalBatches++

				success := d.sendWithRetry(batch, 0)
				if !success {
					d.requeueBatch(append(append([]Event{}, batch...), event))
					return nil
				}

				batch = nil
				batchSize = 0
			}

			batch = append(batch, event)
			batchSize += eventSize
		}

		if dropped > 0 {
			d.config.Hooks.OnDrop(DropInfo{EventCount: dropped, Reason: DropReasonExpired})
		}

		if len(batch) > 0 {
			totalEvents += len(batch)
			totalBatches++

			d.config.Hooks.OnFlush(FlushInfo{EventCount: totalEvents, BatchCount: totalBatches})

			if !d.sendWithRetry(batch, 0) {
				d.requeueBatch(batch)
			}
		}

		return nil
	})
}

func serializedSize(event Event) int {
	data, err := json.Marshal(event)
	if err != nil {
		return 0
	}
	return len(data)
}

func (d *Dispatcher) sendWithRetry(events []Event, attempt int) bool {
	d.retryMu.Lock()
	ctx := d.retryContext
	d.retryMu.Unlock()

	response, err := d.httpClient.Send(ctx, HTTPAdapterContext{
		Endpoint: d.config.Endpoint,
		Events:   events,
		Headers: map[string]string{
			d.config.APIKeyHeader: d.config.APIKey,
			"Content-Type":        "application/json",
		},
		APIKeyHeader: d.config.APIKeyHeader,
	})
	if err != nil {
		return d.handleNetworkError(ctx, err, events, attempt)
	}
	return d.handleResponse(response, events, attempt)
}

func (d *Dispatcher) handleResponse(response *HTTPResponse, events []Event, attempt int) bool {
	switch {
	case response.Status >= 200 && response.Status < 300:
		d.persistBuffer()
		d.config.Hooks.OnSendSuccess(SendSuccessInfo{BatchSize: len(events), Status: response.Status})
		return true

	case response.Status >= 400 && response.Status < 500:
		d.logger.Warn("4xx client error, dropping events")
		d.persistBuffer()
		d.config.Hooks.OnDrop(DropInfo{EventCount: len(events), Reason: DropReasonClientError})
		return true

	case response.Status >= 500:
		return d.handleServerError(response.Status, events, attempt)

	default:
		d.logger.Warn("Unexpected status code, dropping events")
		d.persistBuffer()
		return true
	}
}

func (d *Dispatcher) handleServerError(status int, events []Event, attempt int) bool {
	if attempt < d.config.MaxRetries {
		d.logger.Warn("5xx server error, retrying")

		backoff := CalculateBackoff(attempt, d.config.MinDelay, d.config.MaxDelay, d.config.BackoffFactor)
		d.config.Hooks.OnRetry(RetryInfo{Attempt: attempt + 1, Delay: backoff})

		if err := d.wait(backoff); err != nil {
			return false
		}
		return d.sendWithRetry(events, attempt+1)
	}

	d.logger.Error("5xx server error, max retries reached")
	d.config.Hooks.OnSendFailure(SendFailureInfo{BatchSize: len(events), Error: "5xx: " + strconv.Itoa(status), Attempt: attempt})
	return false
}

func (d *Dispatcher) handleNetworkError(ctx context.Context, err error, events []Event, attempt int) bool {
	if errors.Is(err, ErrDelayAborted) || ctx.Err() != nil {
		return false
	}

	d.logger.Error("Network error occurred")

	if attempt < d.config.MaxRetries {
		backoff := CalculateBackoff(attempt, d.config.MinDelay, d.config.MaxDelay, d.config.BackoffFactor)
		d.config.Hooks.OnRetry(RetryInfo{Attempt: attempt + 1, Delay: backoff})

		if waitErr := d.wait(backoff); waitErr != nil {
			return false
		}
		return d.sendWithRetry(events, attempt+1)
	}

	d.logger.Error("Network error, max retries reached")
	d.config.Hooks.OnSendFailure(SendFailureInfo{BatchSize: len(events), Error: err.Error(), Attempt: attempt})
	return false
}

func (d *Dispatcher) wait(backoff time.Duration) error {
	d.retryMu.Lock()
	ctx := d.retryContext
	d.retryMu.Unlock()
	return Delay(ctx, backoff)
}

func (d *Dispatcher) persistBuffer() {
	err := d.storageMutex.RunAtomic(func() error {
		return d.storage.Save(d.buffer.ToSlice())
	})
	if err == nil {
		return
	}
	var disposed *MutexDisposedError
	if errors.As(err, &disposed) {
		return
	}
	var quota *StorageQuotaExceededError
	if errors.As(err, &quota) {
		d.logger.Warn(quota.Error())
		return
	}
	d.logger.Error("Failed to persist events to storage")
}

func (d *Dispatcher) requeueBatch(batch []Event) {
	merged := append(append([]Event{}, batch...), d.buffer.ToSlice()...)
	d.buffer.FromSlice(merged)
	d.persistBuffer()
}

func (d *Dispatcher) scheduleFlush() {
	d.timerMu.Lock()
	defer d.timerMu.Unlock()

	if d.isDisposed() || d.timer != nil {
		return
	}

	d.timer = time.AfterFunc(d.config.FlushInterval, func() {
		d.timerMu.Lock()
		d.timer = nil
		d.timerMu.Unlock()
		_ = d.Flush()
	})
}

func (d *Dispatcher) stopTimer() {
	d.timerMu.Lock()
	defer d.timerMu.Unlock()

	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}
}

func (d *Dispatcher) isDisposed() bool {
	d.disposedMu.Lock()
	defer d.disposedMu.Unlock()
	return d.disposed
}

// Restore loads persisted events, applies the buffer limit, and schedules a
// flush when events were recovered.
func (d *Dispatcher) Restore() error {
	d.disposedMu.Lock()
	d.disposed = false
	d.disposedMu.Unlock()
	d.flushMutex.Reset()
	d.storageMutex.Reset()
	d.resetRetryContext()

	events, err := d.storage.Load()
	if err != nil {
		d.logger.Error("Failed to restore events from storage")
		return err
	}

	d.buffer.FromSlice(events)

	if d.buffer.Size() > 0 {
		d.scheduleFlush()
	}
	return nil
}

// Dispose aborts retries, stops timers, clears the buffer, releases the mutexes
// and closes storage.
func (d *Dispatcher) Dispose() {
	d.disposedMu.Lock()
	d.disposed = true
	d.disposedMu.Unlock()

	d.retryMu.Lock()
	if d.retryCancel != nil {
		d.retryCancel()
	}
	d.retryMu.Unlock()

	d.stopTimer()
	d.buffer.Clear()
	d.flushMutex.Release()
	d.storageMutex.Release()

	if err := d.storage.Close(); err != nil {
		d.logger.Error("failed to close storage adapter")
	}
}
