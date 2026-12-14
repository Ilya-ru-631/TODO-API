package service

import (
	"context"
	"errors"
	"todo_api/internal/models"
	"todo_api/internal/repository"
)

type TaskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

var (
	ErrDuplicateTitle    = errors.New("a task with such a title already exists")
	ErrActiveTitleActive = repository.ErrActiveTitleActive
	ErrTaskNotFound      = repository.ErrTaskNotFound
	ErrValidation        = repository.ErrValidation
)

func (s *TaskService) Create(ctx context.Context, userID int, t models.Task) (models.Task, error) {
	flag, err := s.repo.ExistsActiveTitle(ctx, userID, t.Title)
	if err != nil {
		return models.Task{}, err
	}

	if flag {
		return models.Task{}, ErrDuplicateTitle
	}	

	t.UserID = userID
	return TaskResult(s.repo.Create(ctx, t))
}

func (s *TaskService) GetAll(ctx context.Context, userID int, pag models.Pagination) ([]models.Task, int, error) {
	tasks, total, err := s.repo.GetAll(ctx, userID, pag)
	if err != nil {
		return []models.Task{}, 0, err
	}
	return tasks, total, nil
}

func (s *TaskService) GetByID(ctx context.Context, id, userID int) (models.Task, error) {
	task, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		return models.Task{}, err
	}
	return task, nil
}

func (s *TaskService) Delete(ctx context.Context, id, userID int) error {
	return s.repo.Delete(ctx, id, userID)
}

func (s *TaskService) Update(ctx context.Context, id, userID int, t models.Task) (models.Task, error) {
	//Заглушка, далее когда появится поле is-progress нужно будет поменять данную функцию
	return TaskResult(s.repo.Update(ctx, id, userID, t))
}

func (s *TaskService) ExistsActiveTitle(ctx context.Context, userID int, title string) (bool, error) {
	return s.repo.ExistsActiveTitle(ctx, userID, title)
}


func TaskResult(t models.Task, err error) (models.Task, error) {
	if err != nil {
		if errors.Is(err, ErrActiveTitleActive) {
			return models.Task{}, ErrDuplicateTitle
		}
		return models.Task{}, err
	}
	return t, nil
}
