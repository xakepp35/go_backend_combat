package postgres

import (
	"context"
	"errors"
	"jobflow/internal/jobs"
	"jobflow/pkg"
	"testing"
	"time"
)

func TestReferenceJobsAndRetry(t *testing.T) {
	ctx := context.Background()
	s, _, _ := teachingStore(t)
	first, err := s.InsertJob(ctx, pkg.InsertJobRequest{Job: pkg.Job{ID: "j", Text: "чай хлеб молоко"}})
	if err != nil || !first.Created || first.Job.Status != pkg.JobQueued {
		t.Fatal(first, err)
	}
	if repeated, err := s.InsertJob(ctx, pkg.InsertJobRequest{Job: pkg.Job{ID: "j", Text: first.Job.Text}}); err != nil || repeated.Created {
		t.Fatal(repeated, err)
	}
	if _, err = s.InsertJob(ctx, pkg.InsertJobRequest{Job: pkg.Job{ID: "j", Text: "other"}}); !errors.Is(err, pkg.ErrConflict) {
		t.Fatal(err)
	}
	for attempt := 1; attempt <= 3; attempt++ {
		var j pkg.Job
		var found bool
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			claimed, claimErr := s.ClaimJob(ctx, pkg.ClaimJobRequest{})
			j, found, err = claimed.Job, claimed.Found, claimErr
			if err != nil {
				t.Fatal(err)
			}
			if found {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if !found || j.Attempts != attempt {
			t.Fatal(j, found)
		}
		completion, err := j.CompleteAttempt("", pkg.ErrTemporary)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.FinishJob(ctx, pkg.FinishJobRequest{ID: j.ID, Attempt: j.Attempts, Completion: completion}); err != nil {
			t.Fatal(err)
		}
	}
	final, err := s.GetJob(ctx, pkg.GetJobRequest{ID: "j"})
	if err != nil || final.Job.Status != "failed" || final.Job.Attempts != 3 {
		t.Fatal(final, err)
	}
}
func TestReferenceWorkersAndRecovery(t *testing.T) {
	ctx := context.Background()
	s, _, _ := teachingStore(t)
	_, err := s.InsertJob(ctx, pkg.InsertJobRequest{Job: pkg.Job{ID: "j", Text: "чай хлеб молоко"}})
	if err != nil {
		t.Fatal(err)
	}
	if claimed, err := s.ClaimJob(ctx, pkg.ClaimJobRequest{}); err != nil || !claimed.Found {
		t.Fatal(claimed, err)
	}
	if _, err = s.RecoverJobs(ctx, pkg.RecoverJobsRequest{}); err != nil {
		t.Fatal(err)
	}
	run, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		_, err := jobs.NewRunner(s, jobs.WordCounter{}).Run(run, pkg.RunJobsRequest{Workers: 2})
		done <- err
	}()
	deadline := time.Now().Add(3 * time.Second)
	var j pkg.Job
	for time.Now().Before(deadline) {
		read, readErr := s.GetJob(ctx, pkg.GetJobRequest{ID: "j"})
		j, err = read.Job, readErr
		if err != nil {
			t.Fatal(err)
		}
		if j.Status == "done" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("workers не остановились")
	}
	if j.Status != "done" || j.Result != "3" {
		t.Fatal(j)
	}
}
