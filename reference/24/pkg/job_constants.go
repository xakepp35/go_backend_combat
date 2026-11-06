package pkg

import "time"

type JobStatus string

const (
	JobQueued         JobStatus = "queued"
	JobRunning        JobStatus = "running"
	JobDone           JobStatus = "done"
	JobFailed         JobStatus = "failed"
	MaxJobAttempts              = 3
	DefaultJobWorkers           = 2
	MaxJobWorkers               = 32
	JobRetryDelay               = 100 * time.Millisecond
	JobPollInterval             = 25 * time.Millisecond
	JobFinishTimeout            = 2 * time.Second
)
