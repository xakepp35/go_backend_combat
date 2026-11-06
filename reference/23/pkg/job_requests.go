package pkg

type SubmitJobRequest struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}
type InsertJobRequest struct{ Job Job }
type GetJobRequest struct{ ID string }
type ClaimJobRequest struct{}
type FinishJobRequest struct {
	ID         string
	Attempt    int
	Completion JobCompletion
}
type RecoverJobsRequest struct{}
type HandleJobRequest struct{ Text string }
type RunJobsRequest struct{ Workers int }
