package entities

import (
	"errors"
	"medical-sas-api/enums"

	"github.com/google/uuid"
)

type Exam struct {
	ID            uuid.UUID        `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	CurrentStatus enums.ExamStatus `json:"current_status" gorm:"type:varchar(20)"`

	StatusHistory []ExamStatusHistory `json:"status_history" gorm:"foreignKey:ExamID"`
}

func (e *Exam) ChangeStatus(
	newStatus enums.ExamStatus,
	changedBy uuid.UUID,
	notes string,
) error {

	allowedTransitions := enums.Transitions[e.CurrentStatus]
	valid := false
	for _, s := range allowedTransitions {
		if s == newStatus {
			valid = true
			break
		}
	}

	if !valid {
		return errors.New("invalid status transition")
	}

	history, err := NewStatusHistory(e.ID, newStatus, changedBy)
	if err != nil {
		return err
	}
	history.Notes = notes

	e.StatusHistory = append(e.StatusHistory, *history)
	e.CurrentStatus = newStatus
	return nil
}
