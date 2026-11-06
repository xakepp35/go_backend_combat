package pkg

type SubmitJobResponse struct {
	Job     Job
	Created bool
}
type InsertJobResponse struct {
	Job     Job
	Created bool
}
type GetJobResponse struct{ Job Job }
type ClaimJobResponse struct {
	Job   Job
	Found bool
}
type FinishJobResponse struct{}
type RecoverJobsResponse struct{}
type HandleJobResponse struct{ Result string }
type RunJobsResponse struct{}
