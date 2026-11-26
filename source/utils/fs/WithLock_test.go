package fs

import "path/filepath"
import "sync"
import "sync/atomic"
import "time"
import "testing" //nolint:import/order

func TestWithLock_Serializes(t *testing.T) {

	path := filepath.Join(t.TempDir(), "state.lock")
	active := int32(0)
	maximum := int32(0)
	wait_group := sync.WaitGroup{}

	for worker := 0; worker < 8; worker++ {

		wait_group.Add(1)

		go func() {

			defer wait_group.Done()

			err := WithLock(path, func() error {

				current := atomic.AddInt32(&active, 1)

				for {

					previous := atomic.LoadInt32(&maximum)

					if current <= previous || atomic.CompareAndSwapInt32(&maximum, previous, current) == true {
						break
					}

				}

				time.Sleep(10 * time.Millisecond)
				atomic.AddInt32(&active, -1)
				return nil

			})

			if err != nil {
				t.Errorf("Expected %v to be nil", err)
			}

		}()

	}

	wait_group.Wait()

	if atomic.LoadInt32(&maximum) != 1 {
		t.Errorf("Expected one lock holder at a time, got %d", maximum)
	}

}
