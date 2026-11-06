package pkg

import "context"

// TaskRepository is the application's outgoing port, implemented by adapters.
// Insert enforces unique IDs atomically. List is sorted by ID and never nil.
// Invalid, conflicting or missing writes leave existing records unchanged.
type TaskRepository interface {
	Insert(context.Context, InsertTaskRequest) (InsertTaskResponse, error)
	Get(context.Context, GetTaskRequest) (GetTaskResponse, error)
	List(context.Context, ListTasksRequest) (ListTasksResponse, error)
	Update(context.Context, UpdateTaskRequest) (UpdateTaskResponse, error)
	Delete(context.Context, DeleteTaskRequest) (DeleteTaskResponse, error)
	Complete(context.Context, CompleteTaskRequest) (CompleteTaskResponse, error)
}

// JobRepository persists acceptance, atomic claims and guarded completions.
// A repeated ID with identical original text returns the existing job.
// Claim returns Found=false for an empty queue or lost contention, not an error.
// Finish requires the running attempt number to match (stale writes conflict).
type JobRepository interface {
	InsertJob(context.Context, InsertJobRequest) (InsertJobResponse, error)
	GetJob(context.Context, GetJobRequest) (GetJobResponse, error)
	ClaimJob(context.Context, ClaimJobRequest) (ClaimJobResponse, error)
	FinishJob(context.Context, FinishJobRequest) (FinishJobResponse, error)
	RecoverJobs(context.Context, RecoverJobsRequest) (RecoverJobsResponse, error)
}

// JobHandler is a registered cooperative handler; arbitrary commands are excluded.
type JobHandler interface {
	Handle(context.Context, HandleJobRequest) (HandleJobResponse, error)
}
