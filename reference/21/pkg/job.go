package pkg

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Job struct {
	ID       string    `json:"id"`
	Text     string    `json:"text"`
	Status   JobStatus `json:"status"`
	Attempts int       `json:"attempts"`
	Result   string    `json:"result"`
	Error    string    `json:"error"`
}

func NewJob(id, text string) (Job, error) {
	j := Job{ID: id, Text: text, Status: JobQueued}
	if strings.TrimSpace(id) == "" || strings.TrimSpace(text) == "" {
		return Job{}, fmt.Errorf("%w: нужны ID и текст задания", ErrInvalid)
	}
	return j, nil
}

// JobCompletion is a domain decision, not a transport status or SQL expression.
type JobCompletion struct {
	Status JobStatus
	Result string
	Error  string
	Delay  time.Duration
}

// CompleteAttempt decides the next state of a claimed attempt.
// Cancellation consumes the attempt and requeues only while budget remains.
func (j Job) CompleteAttempt(result string, cause error) (JobCompletion, error) {
	if j.Status != JobRunning || j.Attempts < 1 || j.Attempts > MaxJobAttempts {
		return JobCompletion{}, fmt.Errorf("%w: завершить можно только взятую попытку", ErrInvalid)
	}
	if cause == nil {
		return JobCompletion{Status: JobDone, Result: result}, nil
	}
	next := JobCompletion{Status: JobFailed, Error: cause.Error()}
	if j.Attempts < MaxJobAttempts && (errors.Is(cause, ErrTemporary) || errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded)) {
		next.Status = JobQueued
		next.Delay = JobRetryDelay
	}
	return next, nil
}

func (r FinishJobRequest) Validate() error {
	if strings.TrimSpace(r.ID) == "" || r.Attempt < 1 || r.Attempt > MaxJobAttempts {
		return ErrInvalid
	}
	c := r.Completion
	switch c.Status {
	case JobQueued:
		if r.Attempt >= MaxJobAttempts || c.Delay < 0 || c.Error == "" || c.Result != "" {
			return ErrInvalid
		}
	case JobDone:
		if c.Error != "" || c.Delay != 0 {
			return ErrInvalid
		}
	case JobFailed:
		if c.Error == "" || c.Result != "" || c.Delay != 0 {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	return nil
}
