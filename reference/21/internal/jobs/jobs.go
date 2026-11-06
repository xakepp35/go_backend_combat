package jobs

import (
	"context"
	"fmt"
	"jobflow/pkg"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"
)

type WordCounter struct{}

var _ pkg.JobHandler = WordCounter{}

func (WordCounter) Handle(ctx context.Context, req pkg.HandleJobRequest) (pkg.HandleJobResponse, error) {
	if err := ctx.Err(); err != nil {
		return pkg.HandleJobResponse{}, err
	}
	result := strconv.Itoa(len(strings.Fields(req.Text)))
	if err := ctx.Err(); err != nil {
		return pkg.HandleJobResponse{}, err
	}
	return pkg.HandleJobResponse{Result: result}, nil
}

// Recovery surrounds the registered handler in the goroutine executing it.
func safeHandle(ctx context.Context, h pkg.JobHandler, req pkg.HandleJobRequest) (res pkg.HandleJobResponse, err error) {
	defer func() {
		if p := recover(); p != nil {
			res = pkg.HandleJobResponse{}
			err = fmt.Errorf("handler panic: %v", p)
		}
	}()
	return h.Handle(ctx, req)
}

type Runner struct {
	repository pkg.JobRepository
	handler    pkg.JobHandler
}

var _ pkg.JobRunner = (*Runner)(nil)

func NewRunner(repository pkg.JobRepository, handler pkg.JobHandler) *Runner {
	return &Runner{repository: repository, handler: handler}
}
func (r *Runner) Run(parent context.Context, req pkg.RunJobsRequest) (pkg.RunJobsResponse, error) {
	if req.Workers < 1 || req.Workers > pkg.MaxJobWorkers {
		return pkg.RunJobsResponse{}, fmt.Errorf("%w: workers must be in 1..%d", pkg.ErrInvalid, pkg.MaxJobWorkers)
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	failures := make(chan error, req.Workers)
	fail := func(err error) { failures <- err; cancel() }
	var wg sync.WaitGroup
	for i := 0; i < req.Workers; i++ {
		wg.Go(func() {
			for {
				if ctx.Err() != nil {
					return
				}
				claimed, err := r.repository.ClaimJob(ctx, pkg.ClaimJobRequest{})
				if err != nil {
					if ctx.Err() == nil {
						fail(err)
					}
					return
				}
				if !claimed.Found {
					timer := time.NewTimer(pkg.JobPollInterval)
					select {
					case <-ctx.Done():
						timer.Stop()
						return
					case <-timer.C:
					}
					continue
				}
				job := claimed.Job
				slog.Info("job started", "job_id", job.ID, "attempt", job.Attempts)
				handled, cause := safeHandle(ctx, r.handler, pkg.HandleJobRequest{Text: job.Text})
				completion, err := job.CompleteAttempt(handled.Result, cause)
				if err != nil {
					fail(err)
					return
				}
				cleanup, stop := context.WithTimeout(context.Background(), pkg.JobFinishTimeout)
				_, err = r.repository.FinishJob(cleanup, pkg.FinishJobRequest{ID: job.ID, Attempt: job.Attempts, Completion: completion})
				stop()
				if err != nil {
					fail(err)
					return
				}
				slog.Info("job finished", "job_id", job.ID, "attempt", job.Attempts, "status", completion.Status, "error", cause)
			}
		})
	}
	wg.Wait()
	select {
	case err := <-failures:
		return pkg.RunJobsResponse{}, err
	default:
		return pkg.RunJobsResponse{}, ctx.Err()
	}
}
