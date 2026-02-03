// Package pool provides goroutine pool management using ants.
package pool

import (
	"sync"
	"sync/atomic"
	"testing"
)

// resetPool resets the pool state for testing
func resetPool() {
	Release()
}

func TestInit(t *testing.T) {
	tests := []struct {
		name        string
		size        int
		wantCap     int
		wantErr     bool
	}{
		{
			name:    "init with default size when zero",
			size:    0,
			wantCap: DefaultPoolSize,
			wantErr: false,
		},
		{
			name:    "init with negative size uses default",
			size:    -1,
			wantCap: DefaultPoolSize,
			wantErr: false,
		},
		{
			name:    "init with custom size",
			size:    100,
			wantCap: 100,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetPool()

			err := Init(tt.size)
			if (err != nil) != tt.wantErr {
				t.Errorf("Init() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if cap := Cap(); cap != tt.wantCap {
				t.Errorf("Cap() = %v, want %v", cap, tt.wantCap)
			}
		})
	}
}

func TestInit_OnlyOnce(t *testing.T) {
	resetPool()

	// First init with size 100
	err := Init(100)
	if err != nil {
		t.Fatalf("First Init() error = %v", err)
	}

	// Second init with size 200 should be ignored due to sync.Once
	err = Init(200)
	if err != nil {
		t.Fatalf("Second Init() error = %v", err)
	}

	// Capacity should still be 100 from first init
	if cap := Cap(); cap != 100 {
		t.Errorf("Cap() = %v, want 100 (first init value)", cap)
	}
}

func TestSubmit(t *testing.T) {
	tests := []struct {
		name       string
		setupPool  bool
		poolSize   int
		taskCount  int
		wantErr    bool
	}{
		{
			name:      "submit to uninitialized pool auto-initializes",
			setupPool: false,
			taskCount: 1,
			wantErr:   false,
		},
		{
			name:      "submit to initialized pool",
			setupPool: true,
			poolSize:  100,
			taskCount: 5,
			wantErr:   false,
		},
		{
			name:      "submit multiple tasks",
			setupPool: true,
			poolSize:  50,
			taskCount: 10,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetPool()

			if tt.setupPool {
				if err := Init(tt.poolSize); err != nil {
					t.Fatalf("Init() error = %v", err)
				}
			}

			var counter int32
			var wg sync.WaitGroup

			for i := 0; i < tt.taskCount; i++ {
				wg.Add(1)
				err := Submit(func() {
					atomic.AddInt32(&counter, 1)
					wg.Done()
				})
				if (err != nil) != tt.wantErr {
					t.Errorf("Submit() error = %v, wantErr %v", err, tt.wantErr)
				}
			}

			wg.Wait()

			if int(counter) != tt.taskCount {
				t.Errorf("counter = %v, want %v", counter, tt.taskCount)
			}
		})
	}
}

func TestRelease(t *testing.T) {
	tests := []struct {
		name      string
		initFirst bool
	}{
		{
			name:      "release initialized pool",
			initFirst: true,
		},
		{
			name:      "release nil pool is safe",
			initFirst: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetPool()

			if tt.initFirst {
				if err := Init(100); err != nil {
					t.Fatalf("Init() error = %v", err)
				}
				if Cap() == 0 {
					t.Error("Pool should be initialized")
				}
			}

			// Should not panic
			Release()

			// After release, Cap should be 0
			if cap := Cap(); cap != 0 {
				t.Errorf("Cap() after Release() = %v, want 0", cap)
			}
		})
	}
}

func TestRelease_AllowsReinit(t *testing.T) {
	resetPool()

	// Init with size 100
	if err := Init(100); err != nil {
		t.Fatalf("First Init() error = %v", err)
	}
	if cap := Cap(); cap != 100 {
		t.Errorf("Cap() = %v, want 100", cap)
	}

	// Release
	Release()

	// Re-init with size 200 should work after release
	if err := Init(200); err != nil {
		t.Fatalf("Second Init() error = %v", err)
	}
	if cap := Cap(); cap != 200 {
		t.Errorf("Cap() after re-init = %v, want 200", cap)
	}
}

func TestRunning(t *testing.T) {
	tests := []struct {
		name      string
		initPool  bool
		wantZero  bool
	}{
		{
			name:     "running on nil pool returns 0",
			initPool: false,
			wantZero: true,
		},
		{
			name:     "running on initialized pool",
			initPool: true,
			wantZero: true, // No tasks submitted yet
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetPool()

			if tt.initPool {
				if err := Init(100); err != nil {
					t.Fatalf("Init() error = %v", err)
				}
			}

			running := Running()
			if tt.wantZero && running != 0 {
				t.Errorf("Running() = %v, want 0", running)
			}
		})
	}
}

func TestFree(t *testing.T) {
	tests := []struct {
		name     string
		initPool bool
		poolSize int
		wantFree int
	}{
		{
			name:     "free on nil pool returns 0",
			initPool: false,
			wantFree: 0,
		},
		{
			name:     "free on initialized pool equals capacity",
			initPool: true,
			poolSize: 100,
			wantFree: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetPool()

			if tt.initPool {
				if err := Init(tt.poolSize); err != nil {
					t.Fatalf("Init() error = %v", err)
				}
			}

			free := Free()
			if free != tt.wantFree {
				t.Errorf("Free() = %v, want %v", free, tt.wantFree)
			}
		})
	}
}

func TestCap(t *testing.T) {
	tests := []struct {
		name     string
		initPool bool
		poolSize int
		wantCap  int
	}{
		{
			name:     "cap on nil pool returns 0",
			initPool: false,
			wantCap:  0,
		},
		{
			name:     "cap on initialized pool",
			initPool: true,
			poolSize: 50,
			wantCap:  50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetPool()

			if tt.initPool {
				if err := Init(tt.poolSize); err != nil {
					t.Fatalf("Init() error = %v", err)
				}
			}

			cap := Cap()
			if cap != tt.wantCap {
				t.Errorf("Cap() = %v, want %v", cap, tt.wantCap)
			}
		})
	}
}

func TestTune(t *testing.T) {
	tests := []struct {
		name       string
		initPool   bool
		initSize   int
		tuneSize   int
		wantCap    int
	}{
		{
			name:     "tune on nil pool is safe",
			initPool: false,
			tuneSize: 200,
			wantCap:  0,
		},
		{
			name:     "tune increases capacity",
			initPool: true,
			initSize: 100,
			tuneSize: 200,
			wantCap:  200,
		},
		{
			name:     "tune decreases capacity",
			initPool: true,
			initSize: 200,
			tuneSize: 50,
			wantCap:  50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetPool()

			if tt.initPool {
				if err := Init(tt.initSize); err != nil {
					t.Fatalf("Init() error = %v", err)
				}
			}

			Tune(tt.tuneSize)

			cap := Cap()
			if cap != tt.wantCap {
				t.Errorf("Cap() after Tune(%d) = %v, want %v", tt.tuneSize, cap, tt.wantCap)
			}
		})
	}
}

func TestConcurrentSubmit(t *testing.T) {
	resetPool()

	if err := Init(100); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	const numGoroutines = 50
	const tasksPerGoroutine = 10

	var counter int32
	var wg sync.WaitGroup

	// Launch multiple goroutines that submit tasks concurrently
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < tasksPerGoroutine; j++ {
				var taskWg sync.WaitGroup
				taskWg.Add(1)
				err := Submit(func() {
					atomic.AddInt32(&counter, 1)
					taskWg.Done()
				})
				if err != nil {
					t.Errorf("Submit() error = %v", err)
				}
				taskWg.Wait()
			}
		}()
	}

	wg.Wait()

	expected := int32(numGoroutines * tasksPerGoroutine)
	if counter != expected {
		t.Errorf("counter = %v, want %v", counter, expected)
	}
}

func TestDefaultPoolSize(t *testing.T) {
	if DefaultPoolSize != 10000 {
		t.Errorf("DefaultPoolSize = %v, want 10000", DefaultPoolSize)
	}
}
