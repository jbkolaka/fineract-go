package samplingoutput

import "time"

type TaskScheduler interface {
	Schedule(fn func(), initialDelay, period time.Duration)
}
