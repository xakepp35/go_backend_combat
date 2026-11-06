package app

import (
	"context"
	"jobflow/pkg"
)

type JobService struct{ repository pkg.JobRepository }

var _ pkg.JobService = (*JobService)(nil)

func NewJobService(repository pkg.JobRepository) *JobService {
	return &JobService{repository: repository}
}
func (s *JobService) SubmitJob(ctx context.Context, req pkg.SubmitJobRequest) (pkg.SubmitJobResponse, error) {
	if err := ctx.Err(); err != nil {
		return pkg.SubmitJobResponse{}, err
	}
	j, err := pkg.NewJob(req.ID, req.Text)
	if err != nil {
		return pkg.SubmitJobResponse{}, err
	}
	saved, err := s.repository.InsertJob(ctx, pkg.InsertJobRequest{Job: j})
	if err != nil {
		return pkg.SubmitJobResponse{}, err
	}
	return pkg.SubmitJobResponse{Job: saved.Job, Created: saved.Created}, nil
}
func (s *JobService) GetJob(ctx context.Context, req pkg.GetJobRequest) (pkg.GetJobResponse, error) {
	if err := ctx.Err(); err != nil {
		return pkg.GetJobResponse{}, err
	}
	return s.repository.GetJob(ctx, req)
}
