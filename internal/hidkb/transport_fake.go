package hidkb

import (
	"fmt"
	"sync"
	"time"
)

// fakeTransport records report traffic for Device tests.
type fakeTransport struct {
	mu       sync.Mutex
	features [][]byte
	outputs  [][]byte
	reads    [][]byte
	readIdx  int
	gets     [][]byte
	getIdx   int
	closed   bool
}

func newFakeTransport() *fakeTransport {
	return &fakeTransport{}
}

func (f *fakeTransport) SendFeature(payload []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.features = append(f.features, append([]byte{}, payload...))
	return nil
}

func (f *fakeTransport) GetFeature(reportID byte, size int) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_ = reportID
	_ = size
	if f.getIdx >= len(f.gets) {
		return nil, fmt.Errorf("no canned GetFeature reply")
	}
	reply := f.gets[f.getIdx]
	f.getIdx++
	return append([]byte{}, reply...), nil
}

func (f *fakeTransport) SendOutput(payload []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.outputs = append(f.outputs, append([]byte{}, payload...))
	return nil
}

func (f *fakeTransport) Read(timeout time.Duration) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_ = timeout
	if f.readIdx >= len(f.reads) {
		return nil, fmt.Errorf("no canned Read reply")
	}
	reply := f.reads[f.readIdx]
	f.readIdx++
	return append([]byte{}, reply...), nil
}

func (f *fakeTransport) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

func (f *fakeTransport) featurePayloads() [][]byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([][]byte, len(f.features))
	for i, p := range f.features {
		out[i] = append([]byte{}, p...)
	}
	return out
}

func (f *fakeTransport) outputPayloads() [][]byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([][]byte, len(f.outputs))
	for i, p := range f.outputs {
		out[i] = append([]byte{}, p...)
	}
	return out
}
