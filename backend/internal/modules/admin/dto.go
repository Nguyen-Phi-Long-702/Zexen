package admin

import (
	"time"

	"zexen/internal/middleware"
)

type Hide struct {
	Hidden *bool           `json:"hidden" validate:"required"`
	Reason middleware.Text `json:"reason" validate:"min=1,max=200"`
}

type Ban struct {
	Banned *bool           `json:"banned" validate:"required"`
	Reason middleware.Text `json:"reason" validate:"min=1,max=200"`
}

type BanResult struct {
	UserID string `json:"user_id"`
	Banned bool   `json:"banned"`
}

type DeleteAccount struct {
	Confirm   string          `json:"confirm" validate:"eq=DELETE"`
	Reference middleware.Text `json:"verified_request_ref" validate:"min=1,max=120"`
}

type Operation struct {
	ID    string `json:"operation_id"`
	State string `json:"state"`
}

type Deletion struct {
	Operation
	RequestedAt   time.Time  `json:"requested_at"`
	CompletedAt   *time.Time `json:"completed_at"`
	RemainingJobs int        `json:"remaining_jobs"`
	FailedJobs    int        `json:"failed_jobs"`
	LastErrorCode *string    `json:"last_error_code"`
}

type Batch struct {
	Kind       string  `json:"kind" validate:"oneof=cleanup embedding reconcile purge"`
	Limit      *int    `json:"limit" validate:"required_without=RetryJobID,excluded_with=RetryJobID,omitempty,min=1,max=100"`
	RetryJobID *string `json:"retry_job_id" validate:"omitempty,uuid"`
}

func (b Batch) Valid() bool {
	if b.Kind == "cleanup" || b.Kind == "embedding" {
		return b.Limit == nil || *b.Limit <= 20
	}
	return b.RetryJobID == nil
}

type BatchResult struct {
	Processed int `json:"processed"`
	Pending   int `json:"pending"`
	Failed    int `json:"failed"`
}

type FailedJob struct {
	ID        string  `json:"id"`
	Kind      string  `json:"kind"`
	ErrorCode *string `json:"error_code"`
	Attempts  int     `json:"attempts"`
}

type Maintenance struct {
	Cleanup struct {
		Pending       int        `json:"pending"`
		Running       int        `json:"running"`
		Failed        int        `json:"failed"`
		OldestPending *time.Time `json:"oldest_pending_at"`
	} `json:"cleanup"`
	Embedding struct {
		Pending int `json:"pending"`
		Failed  int `json:"failed"`
	} `json:"embedding"`
	FailedJobs middleware.Items[FailedJob] `json:"failed_jobs"`
	Quota      struct {
		State      string     `json:"state"`
		MeasuredAt *time.Time `json:"measured_at"`
	} `json:"quota"`
	CheckedAt time.Time `json:"checked_at"`
}
