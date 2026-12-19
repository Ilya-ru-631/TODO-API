package handler

import (
	"encoding/json"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"todo_api/internal/apierror"
	"todo_api/internal/models"
	"todo_api/internal/service"
)

const (
	defaultPage  = 1
	defaultLimit = 5
	minPage      = 1
	maxPage      = 1000
	minLimit     = 1
	maxLimit     = 20
)

func parseIntParam(str string, def int, minVal int, maxVal int) (int, error) {
	if str == "" {
		return def, nil
	}

	parseStr, err := strconv.Atoi(str)
	if err != nil {
		return 0, err
	}

	if parseStr < minVal {
		return minVal, nil
	}

	if parseStr > maxVal {
		return maxVal, nil
	}

	return parseStr, nil
}

func parsePagination(r *http.Request) (models.Pagination, string, error) {
	page := r.URL.Query().Get("page")
	limit := r.URL.Query().Get("limit")

	pageParse, err := parseIntParam(page, defaultPage, minPage, maxPage)
	if err != nil {
		return models.Pagination{}, "page", err
	}

	limitParse, err := parseIntParam(limit, defaultLimit, minLimit, maxLimit)
	if err != nil {
		return models.Pagination{}, "limit", err
	}

	res := models.Pagination{
		Page:  pageParse,
		Limit: limitParse,
	}

	return res, "", nil
}

type TaskHandler struct {
	service *service.TaskService
	log     *slog.Logger
}

var LimitForBodyLength = 500

func NewTaskHandler(svc *service.TaskService, log *slog.Logger) *TaskHandler {
	return &TaskHandler{service: svc, log: log}
}

// GetAll godoc
//
//	@Summary		Список задач
//	@Description	Возвращает задачи текущего пользователя с постраничной навигацией.
//	@Tags			tasks
//	@Produce		json
//	@Security		BearerAuth
//	@Param			page	query		int	false	"Номер страницы"	minimum(1)	maximum(1000)	default(1)
//	@Param			limit	query		int	false	"Размер страницы"	minimum(1)	maximum(20)		default(5)
//	@Success		200		{object}	handler.TaskListResponse
//	@Failure		400		{object}	apierror.Response
//	@Failure		401		{object}	apierror.Response
//	@Failure		500		{object}	apierror.Response
//	@Router			/tasks/ [get]
func (h *TaskHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userIDKey).(int)
	if !ok {
		apierror.Write(w, http.StatusUnauthorized, apierror.CodeUnauthorized, "Unauthorized user")
		return
	}

	pagination, fieldError, err := parsePagination(r)
	if err != nil {
		apierror.WriteValidation(w, apierror.CodeValidation, "Parameter pagination must be a number", fieldError)
		return
	}

	tasks, total, err := h.service.GetAll(r.Context(), userID, pagination)
	if err != nil {
		h.log.ErrorContext(r.Context(), "failed to get tasks",
			slog.Int("user_id", userID),
			slog.Any("err", err),
		)
		apierror.Write(w, http.StatusInternalServerError, apierror.CodeInternal, "Internal server error")
		return
	}

	response := TaskListResponse{
		Tasks:      tasks,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		Total:      total,
		TotalPages: pagination.TotalPages(total),
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.log.ErrorContext(r.Context(), "failed to encode response",
			slog.Any("err", err),
		)
	}
}

// GetByID godoc
//
//	@Summary		Задача по идентификатору
//	@Description	Возвращает одну задачу по заданному идентификатору.
//	@Tags			tasks
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID задачи"
//	@Success		200	{object}	models.Task
//	@Failure		400	{object}	apierror.Response
//	@Failure		401	{object}	apierror.Response
//	@Failure		404	{object}	apierror.Response
//	@Failure		500	{object}	apierror.Response
//	@Router			/tasks/{id} [get]
func (h *TaskHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		apierror.Write(w, http.StatusBadRequest, apierror.CodeInvalidID, "Id must be a number")
		return
	}

	userID, ok := r.Context().Value(userIDKey).(int)
	if !ok {
		apierror.Write(w, http.StatusUnauthorized, apierror.CodeUnauthorized, "Unauthorized user")
		return
	}

	task, err := h.service.GetByID(r.Context(), id, userID)
	if err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			apierror.Write(w, http.StatusNotFound, apierror.CodeTaskNotFound, "Not found task with this id")
			return
		}

		h.log.ErrorContext(r.Context(), "failed to get task",
			slog.Int("task_id", id),
			slog.Int("user_id", userID),
			slog.Any("err", err),
		)
		apierror.Write(w, http.StatusInternalServerError, apierror.CodeInternal, "Internal server error")
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(task); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

// Create godoc
//
//	@Summary		Создание задачи
//	@Description	Создаёт задачу с обязательным полем title. Поле description необязательное. Дубликат активной задачи возвращает 409.
//	@Tags			tasks
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		handler.CreateTaskRequest	true	"Данные задачи"
//	@Success		201		{object}	models.Task
//	@Failure		400		{object}	apierror.Response
//	@Failure		401		{object}	apierror.Response
//	@Failure		409		{object}	apierror.Response
//	@Failure		500		{object}	apierror.Response
//	@Router			/tasks/ [post]
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userIDKey).(int)
	if !ok {
		apierror.Write(w, http.StatusUnauthorized, apierror.CodeUnauthorized, "Unauthorized user")
		return
	}

	var req CreateTaskRequest

	r.Body = http.MaxBytesReader(w, r.Body, int64(LimitForBodyLength))

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apierror.Write(w, http.StatusBadRequest, apierror.CodeInvalidJSON, "Incorrect json")
		return
	}
	defer func() {
		_ = r.Body.Close()
	}()

	titleClear := strings.TrimSpace(req.Title)
	if titleClear == "" {
		apierror.WriteValidation(w, apierror.CodeValidation, "Empty title", "title")
		return
	}

	req.Title = titleClear

	task, err := h.service.Create(r.Context(), userID, req.ToTask())
	if err != nil {
		if errors.Is(err, service.ErrDuplicateTitle) {
			apierror.Write(w, http.StatusConflict, apierror.CodeDuplicateTitle, "A task with such a title already exists")
			return
		}
		h.log.ErrorContext(r.Context(), "failed to create task",
			slog.Int("user_id", userID),
			slog.Any("err", err),
		)
		apierror.Write(w, http.StatusInternalServerError, apierror.CodeInternal, "Internal server error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(task); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

// Update godoc
//
//	@Summary		Обновляет задачу
//	@Description	Обновляет поля задачи, выбранной по идентификатору. Поле title обязательно.
//	@Tags			tasks
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"ID задачи"
//	@Param			request	body		handler.UpdateTaskRequest	true	"Данные задачи"
//	@Success		200		{object}	models.Task
//	@Failure		400		{object}	apierror.Response
//	@Failure		401		{object}	apierror.Response
//	@Failure		404		{object}	apierror.Response
//	@Failure		500		{object}	apierror.Response
//	@Router			/tasks/{id} [put]
func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userIDKey).(int)
	if !ok {
		apierror.Write(w, http.StatusUnauthorized, apierror.CodeUnauthorized, "Unauthorized user")
		return
	}

	var req UpdateTaskRequest

	r.Body = http.MaxBytesReader(w, r.Body, int64(LimitForBodyLength))

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apierror.Write(w, http.StatusBadRequest, apierror.CodeInvalidJSON, "Incorrect json")
		return
	}
	defer func() {
		_ = r.Body.Close()
	}()

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		apierror.Write(w, http.StatusBadRequest, apierror.CodeInvalidID, "Id must be a number")
		return
	}

	titleClear := strings.TrimSpace(req.Title)
	if titleClear == "" {
		apierror.WriteValidation(w, apierror.CodeValidation, "Empty title", "title")
		return
	}

	req.Title = titleClear

	task, err := h.service.Update(r.Context(), id, userID, req.ToTask())
	if err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			apierror.Write(w, http.StatusNotFound, apierror.CodeTaskNotFound, "Not found task with this id")
			return
		}
		if errors.Is(err, service.ErrValidation) {
			apierror.WriteValidation(w, apierror.CodeValidation, err.Error(), "title")
			return
		}
		h.log.ErrorContext(r.Context(), "failed to update task",
			slog.Int("task_id", id),
			slog.Int("user_id", userID),
			slog.Any("err", err),
		)
		apierror.Write(w, http.StatusInternalServerError, apierror.CodeInternal, "Internal server error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(task); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

// Delete godoc
//
//	@Summary		Удаление задачи
//	@Description	Удаление задачи по выбранному идентификатору.
//	@Tags			tasks
//	@Security		BearerAuth
//	@Param			id	path	int	true	"ID задачи"
//	@Success		204	"No Content"
//	@Failure		400	{object}	apierror.Response
//	@Failure		401	{object}	apierror.Response
//	@Failure		404	{object}	apierror.Response
//	@Failure		500	{object}	apierror.Response
//	@Router			/tasks/{id} [delete]
func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		apierror.Write(w, http.StatusBadRequest, apierror.CodeInvalidID, "Id must be a number")
		return
	}

	userID, ok := r.Context().Value(userIDKey).(int)
	if !ok {
		apierror.Write(w, http.StatusUnauthorized, apierror.CodeUnauthorized, "Unauthorized user")
		return
	}

	if err := h.service.Delete(r.Context(), id, userID); err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			apierror.Write(w, http.StatusNotFound, apierror.CodeTaskNotFound, "Not found task with this id")
			return
		}
		h.log.ErrorContext(r.Context(), "failed to delete task",
			slog.Int("task_id", id),
			slog.Int("user_id", userID),
			slog.Any("err", err),
		)
		apierror.Write(w, http.StatusInternalServerError, apierror.CodeInternal, "Internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
