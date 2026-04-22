package service

import (
	"context"
	"fmt"

	"github.com/benderxyz/taskflow/internal/domain"
	"github.com/benderxyz/taskflow/internal/repository"
	"github.com/benderxyz/taskflow/internal/websocket"
)

type TaskService struct {
	repo *repository.TaskRepository
	hub  *websocket.Hub
}

func NewTaskService(repo *repository.TaskRepository, hub *websocket.Hub) *TaskService {
	return &TaskService{
		repo: repo,
		hub:  hub,
	}
}

func (s *TaskService) CreateTask(ctx context.Context, userID int64, req *domain.CreateTaskRequest) (*domain.Task, error) {
	task := &domain.Task{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
	}

	if task.Status == "" {
		task.Status = domain.TaskStatusTodo
	}
	if task.Priority == "" {
		task.Priority = domain.TaskPriorityMedium
	}

	if err := s.repo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	// Отправляем WebSocket уведомление
	if s.hub != nil {
		s.hub.BroadcastToUser(userID, "task_created", task)
	}

	return task, nil
}

func (s *TaskService) GetTask(ctx context.Context, userID, taskID int64) (*domain.Task, error) {
	task, err := s.repo.GetByID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("task not found: %w", err)
	}

	if task.UserID != userID {
		return nil, fmt.Errorf("access denied")
	}

	return task, nil
}

func (s *TaskService) ListTasks(ctx context.Context, userID int64, filter domain.TaskFilter) ([]*domain.Task, error) {
	filter.UserID = userID
	return s.repo.List(ctx, filter)
}

func (s *TaskService) UpdateTask(ctx context.Context, userID, taskID int64, req *domain.UpdateTaskRequest) (*domain.Task, error) {
	task, err := s.repo.GetByID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("task not found: %w", err)
	}

	if task.UserID != userID {
		return nil, fmt.Errorf("access denied")
	}

	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.Status != nil {
		task.Status = *req.Status
	}
	if req.Priority != nil {
		task.Priority = *req.Priority
	}
	if req.DueDate != nil {
		task.DueDate = req.DueDate
	}

	if err := s.repo.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}

	// Отправляем WebSocket уведомление
	if s.hub != nil {
		s.hub.BroadcastToUser(userID, "task_updated", task)
	}

	return task, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, userID, taskID int64) error {
	task, err := s.repo.GetByID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("task not found: %w", err)
	}

	if task.UserID != userID {
		return fmt.Errorf("access denied")
	}

	if err := s.repo.Delete(ctx, taskID); err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	// Отправляем WebSocket уведомление
	if s.hub != nil {
		s.hub.BroadcastToUser(userID, "task_deleted", map[string]int64{"id": taskID})
	}

	return nil
}
