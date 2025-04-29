package enums

type ExamStatus string

const (
	ExamStatusPending    ExamStatus = "pending"
	ExamStatusInProgress ExamStatus = "in_progress"
	ExamStatusCompleted  ExamStatus = "completed"
	ExamStatusCancelled  ExamStatus = "cancelled"
)

var Transitions = map[ExamStatus][]ExamStatus{
	ExamStatusPending:    {ExamStatusInProgress, ExamStatusCancelled},
	ExamStatusInProgress: {ExamStatusCompleted, ExamStatusCancelled},
	ExamStatusCompleted:  {},
	ExamStatusCancelled:  {},
}

func (s ExamStatus) Valid() bool {
	switch s {
	case ExamStatusPending, ExamStatusInProgress, ExamStatusCompleted, ExamStatusCancelled:
		return true
	}
	return false
}
