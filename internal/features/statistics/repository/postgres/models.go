package statistics_postgres_repository

import (
	"time"

	"github.com/Selery17/Kim-repository/internal/core/domain"
)

type TaskModel struct {
	ID           int
	Version      int
	Title        string
	Description  *string
	Completed    bool
	CreatedAt    time.Time
	CompletedAt  *time.Time
	AuthorUserID int
}

func taskDomainFromModel(taskModel TaskModel) domain.Task {
	return domain.NewTask(
		taskModel.ID,
		taskModel.Version,
		taskModel.Title,
		taskModel.Description,
		taskModel.Completed,
		taskModel.CreatedAt,
		taskModel.CompletedAt,
		taskModel.AuthorUserID,
	)
}
func taskDomainsFromModels(taskModel []TaskModel) []domain.Task {
	domains := make([]domain.Task, len(taskModel))
	for i, model := range taskModel {
		domains[i] = taskDomainFromModel(model)
	}
	return domains
}
