package api

import (
	"context"
	"log/slog"

	"github.com/SaimonWoidig/todo/backend/pkg/model"
	"github.com/SaimonWoidig/todo/backend/pkg/repository"
	"github.com/SaimonWoidig/todo/backend/pkg/util"
	slogstrict "github.com/go-swiss/slog-strict"
)

var _ StrictServerInterface = (*TodoApi)(nil)

type TodoApi struct {
	logger slogstrict.Logger
	repo   *repository.TodoRepository
}

func (s *TodoApi) CompleteTodo(ctx context.Context, request CompleteTodoRequestObject) (CompleteTodoResponseObject, error) {
	todo, err := s.repo.GetTodo(ctx, request.Id)
	if err != nil {
		return CompleteTodo500JSONResponse{Error: InternalServerError(nil)}, nil
	}
	if todo == nil {
		return CompleteTodo404JSONResponse{Error: NotFoundError(nil)}, nil
	}
	todo.IsDone = true

	updated, err := s.repo.SaveTodo(ctx, todo)
	if err != nil {
		s.logger.Error(ctx, "cannot mark todo as complete", err, slog.String("id", request.Id.String()))
		return CompleteTodo500JSONResponse{Error: InternalServerError(nil)}, nil
	}

	return CompleteTodo200JSONResponse{Data: (*Todo)(updated)}, nil
}

func (s *TodoApi) CreateTodo(ctx context.Context, request CreateTodoRequestObject) (CreateTodoResponseObject, error) {
	todo := &model.Todo{
		Title:       request.Body.Title,
		Description: request.Body.Description,
	}

	created, err := s.repo.SaveTodo(ctx, todo)
	if err != nil {
		s.logger.Error(ctx, "cannot create todo", err)
		return CreateTodo500JSONResponse{Error: InternalServerError(nil)}, nil
	}

	return CreateTodo201JSONResponse{Data: (*Todo)(created)}, nil
}

func (s *TodoApi) DeleteTodo(ctx context.Context, request DeleteTodoRequestObject) (DeleteTodoResponseObject, error) {
	err := s.repo.DeleteTodo(ctx, request.Id)
	if err != nil {
		s.logger.Error(ctx, "cannot delete todo", err, slog.String("id", request.Id.String()))
		return DeleteTodo500JSONResponse{Error: InternalServerError(nil)}, nil
	}

	return DeleteTodo204Response{}, nil
}

func (s *TodoApi) GetTodo(ctx context.Context, request GetTodoRequestObject) (GetTodoResponseObject, error) {
	todo, err := s.repo.GetTodo(ctx, request.Id)
	if err != nil {
		s.logger.Error(ctx, "cannot get todo", err, slog.String("id", request.Id.String()))
		return GetTodo500JSONResponse{Error: InternalServerError(nil)}, nil
	}

	if todo == nil {
		return GetTodo404JSONResponse{Error: NotFoundError(nil)}, nil
	}

	return GetTodo200JSONResponse{Data: (*Todo)(todo)}, nil
}

func (s *TodoApi) IncompleteTodo(ctx context.Context, request IncompleteTodoRequestObject) (IncompleteTodoResponseObject, error) {
	todo, err := s.repo.GetTodo(ctx, request.Id)
	if err != nil {
		return IncompleteTodo500JSONResponse{Error: InternalServerError(nil)}, nil
	}
	if todo == nil {
		return IncompleteTodo404JSONResponse{Error: NotFoundError(nil)}, nil
	}
	todo.IsDone = false

	updated, err := s.repo.SaveTodo(ctx, todo)
	if err != nil {
		s.logger.Error(ctx, "cannot mark todo as complete", err, slog.String("id", request.Id.String()))
		return IncompleteTodo500JSONResponse{Error: InternalServerError(nil)}, nil
	}

	return IncompleteTodo200JSONResponse{Data: (*Todo)(updated)}, nil
}

func (s *TodoApi) ListTodos(ctx context.Context, request ListTodosRequestObject) (ListTodosResponseObject, error) {
	limit := request.Params.Limit
	offset := request.Params.Offset
	s.logger.Info(ctx, "limit offset dump", slog.Int("limit", limit), slog.Int("offset", offset))

	var isDone *bool = nil

	if request.Params.Status != nil {
		status := *request.Params.Status
		if status == Incomplete {
			isDone = util.Ptr(false)
		}
		if status == Complete {
			isDone = util.Ptr(true)
		}
	}

	todos, err := s.repo.GetTodos(ctx, limit, offset, isDone)
	if err != nil {
		s.logger.Error(ctx, "cannot list all todos", err, slog.Group(
			"params", slog.Int("limit", limit), slog.Int("offset", offset),
		))
		return ListTodos500JSONResponse{Error: InternalServerError(nil)}, nil
	}
	todoCountPtr, err := s.repo.GetTodoCount(ctx, isDone)
	if err != nil {
		s.logger.Error(ctx, "cannot get todo count", err, slog.Group(
			"params", slog.Int("limit", limit), slog.Int("offset", offset),
		))
		return ListTodos500JSONResponse{Error: InternalServerError(nil)}, nil
	}
	todoCount := 0
	if todoCountPtr != nil {
		todoCount = *todoCountPtr
	}

	data := []Todo{}
	for _, t := range todos {
		data = append(data, Todo(*t))
	}
	metadata := PaginationMeta{
		Total: todoCount,
	}

	return ListTodos200JSONResponse{Data: &data, Meta: &metadata}, nil
}

func (s *TodoApi) UpdateTodo(ctx context.Context, request UpdateTodoRequestObject) (UpdateTodoResponseObject, error) {
	todo, err := s.repo.GetTodo(ctx, request.Id)
	if err != nil {
		return UpdateTodo500JSONResponse{Error: InternalServerError(nil)}, nil
	}
	if todo == nil {
		return UpdateTodo404JSONResponse{Error: NotFoundError(nil)}, nil
	}

	wasUpdated := false
	if request.Body.Title != nil {
		wasUpdated = true
		todo.Title = *request.Body.Title
	}
	if request.Body.Description != nil {
		wasUpdated = true
		*todo.Description = *request.Body.Description
	}
	if request.Body.IsDone != nil {
		wasUpdated = true
		todo.IsDone = *request.Body.IsDone
	}
	if !wasUpdated {
		return UpdateTodo400JSONResponse{Error: BadRequestError(&map[string]any{"message": "atleast one field must be updated"})}, nil
	}

	updated, err := s.repo.SaveTodo(ctx, todo)
	if err != nil {
		s.logger.Error(ctx, "cannot update todo", err, slog.String("id", request.Id.String()))
		return UpdateTodo500JSONResponse{Error: InternalServerError(nil)}, nil
	}

	return UpdateTodo200JSONResponse{Data: (*Todo)(updated)}, nil
}

func NewTodoApi(logger slogstrict.Logger, repo *repository.TodoRepository) *TodoApi {
	return &TodoApi{
		logger: logger,
		repo:   repo,
	}
}
