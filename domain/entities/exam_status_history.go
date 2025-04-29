package entities

import (
	"errors"
	"medical-sas-api/enums"
	"time"

	"github.com/google/uuid"
)

type ExamStatusHistory struct {
	ID        uuid.UUID        `json:"id" gorm:"type:uuid;primaryKey"`
	ExamID    uuid.UUID        `json:"exam_id" gorm:"type:uuid;not null;index"`
	Status    enums.ExamStatus `json:"status" gorm:"type:varchar(20)"`
	ChangedBy uuid.UUID        `json:"changed_by" gorm:"type:uuid"`
	Notes     string           `json:"notes" gorm:"type:text"`
	CreatedAt time.Time        `json:"created_at" gorm:"autoCreateTime"`
}

func NewStatusHistory(
	examID uuid.UUID,
	status enums.ExamStatus,
	changedBy uuid.UUID,
) (*ExamStatusHistory, error) {
	if !status.Valid() {
		return nil, errors.New("invalid exam status")
	}

	return &ExamStatusHistory{
		ID:        uuid.New(),
		ExamID:    examID,
		Status:    status,
		ChangedBy: changedBy,
		CreatedAt: time.Now().UTC(),
	}, nil
}
