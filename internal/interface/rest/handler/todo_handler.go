package handler

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/isurugikeito/todo-app-backend/internal/domain/entity"
	"github.com/isurugikeito/todo-app-backend/internal/usecase"
	"github.com/isurugikeito/todo-app-backend/internal/usecase/dto"
	"github.com/isurugikeito/todo-app-backend/pkg/errors"
	"github.com/isurugikeito/todo-app-backend/pkg/logger"
	pkgValidator "github.com/isurugikeito/todo-app-backend/pkg/validator"
	"go.uber.org/zap"
)

// TodoHandler はTODO関連のHTTPハンドラー
type TodoHandler struct {
	todoUsecase usecase.TodoUsecase
}

// NewTodoHandler は新しいTodoHandlerを作成
func NewTodoHandler(todoUsecase usecase.TodoUsecase) *TodoHandler {
	return &TodoHandler{
		todoUsecase: todoUsecase,
	}
}

// CreateTodo はTODOを作成
// @Summary      Create a new TODO
// @Description  Create a new TODO item
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        todo  body      dto.CreateTodoInput  true  "TODO data"
// @Success      201   {object}  dto.TodoOutput
// @Failure      400   {object}  map[string]interface{}
// @Failure      422   {object}  map[string]interface{}
// @Failure      500   {object}  map[string]interface{}
// @Router       /todos [post]
func (h *TodoHandler) CreateTodo(c echo.Context) error {
	var input dto.CreateTodoInput

	// リクエストボディをバインド
	if err := c.Bind(&input); err != nil {
		logger.Warn("Failed to bind request", zap.Error(err))
		return errors.NewBadRequestError("Invalid request body")
	}

	// バリデーション
	if err := c.Validate(&input); err != nil {
		validationErrs, ok := pkgValidator.GetValidationErrors(err)
		if ok {
			return errors.NewValidationError("Validation failed").WithDetails(map[string]interface{}{
				"errors": validationErrs,
			})
		}
		return errors.NewBadRequestError(err.Error())
	}

	// ユースケース実行
	output, err := h.todoUsecase.CreateTodo(c.Request().Context(), &input)
	if err != nil {
		logger.Error("Failed to create todo", zap.Error(err))
		return errors.ConvertDomainError(err)
	}

	logger.Info("TODO created successfully", zap.String("id", output.ID.String()))
	return c.JSON(http.StatusCreated, output)
}

// GetTodo はIDでTODOを取得
// @Summary      Get a TODO by ID
// @Description  Get a TODO item by its ID
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "TODO ID"
// @Success      200  {object}  dto.TodoOutput
// @Failure      400  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /todos/{id} [get]
func (h *TodoHandler) GetTodo(c echo.Context) error {
	// パラメータ取得
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		logger.Warn("Invalid TODO ID format", zap.String("id", idStr))
		return errors.NewBadRequestError("Invalid TODO ID format")
	}

	// ユースケース実行
	output, err := h.todoUsecase.GetTodo(c.Request().Context(), id)
	if err != nil {
		logger.Error("Failed to get todo", zap.String("id", id.String()), zap.Error(err))
		return errors.ConvertDomainError(err)
	}

	return c.JSON(http.StatusOK, output)
}

// ListTodos はTODO一覧を取得
// @Summary      List TODOs
// @Description  Get a list of TODOs with filtering, sorting, and pagination
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        status     query     string  false  "Filter by status (TODO, IN_PROGRESS, DONE)"
// @Param        priority   query     string  false  "Filter by priority (LOW, MEDIUM, HIGH)"
// @Param        sort_by    query     string  false  "Sort by field (createdAt, updatedAt, dueDate, priority)"  default(createdAt)
// @Param        sort_order query     string  false  "Sort order (asc, desc)"  default(desc)
// @Param        page       query     int     false  "Page number"  default(1)  minimum(1)
// @Param        page_size  query     int     false  "Page size"  default(20)  minimum(1)  maximum(100)
// @Success      200        {object}  dto.TodoListOutput
// @Failure      400        {object}  map[string]interface{}
// @Failure      422        {object}  map[string]interface{}
// @Failure      500        {object}  map[string]interface{}
// @Router       /todos [get]
func (h *TodoHandler) ListTodos(c echo.Context) error {
	query := &dto.ListTodosQuery{}

	// クエリパラメータ取得
	if status := c.QueryParam("status"); status != "" {
		s := entity.TodoStatus(status)
		query.Status = &s
	}

	if priority := c.QueryParam("priority"); priority != "" {
		p := entity.TodoPriority(priority)
		query.Priority = &p
	}

	query.SortBy = c.QueryParam("sort_by")
	query.SortOrder = c.QueryParam("sort_order")

	if page := c.QueryParam("page"); page != "" {
		if p, err := strconv.Atoi(page); err == nil {
			query.Page = p
		}
	}

	if pageSize := c.QueryParam("page_size"); pageSize != "" {
		if ps, err := strconv.Atoi(pageSize); err == nil {
			query.PageSize = ps
		}
	}

	// バリデーション
	if err := c.Validate(query); err != nil {
		validationErrs, ok := pkgValidator.GetValidationErrors(err)
		if ok {
			return errors.NewValidationError("Validation failed").WithDetails(map[string]interface{}{
				"errors": validationErrs,
			})
		}
		return errors.NewBadRequestError(err.Error())
	}

	// ユースケース実行
	output, err := h.todoUsecase.ListTodos(c.Request().Context(), query)
	if err != nil {
		logger.Error("Failed to list todos", zap.Error(err))
		return errors.ConvertDomainError(err)
	}

	return c.JSON(http.StatusOK, output)
}

// UpdateTodo はTODOを更新
// @Summary      Update a TODO
// @Description  Update a TODO item
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        id    path      string                true  "TODO ID"
// @Param        todo  body      dto.UpdateTodoInput   true  "TODO data"
// @Success      200   {object}  dto.TodoOutput
// @Failure      400   {object}  map[string]interface{}
// @Failure      404   {object}  map[string]interface{}
// @Failure      422   {object}  map[string]interface{}
// @Failure      500   {object}  map[string]interface{}
// @Router       /todos/{id} [put]
func (h *TodoHandler) UpdateTodo(c echo.Context) error {
	// パラメータ取得
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		logger.Warn("Invalid TODO ID format", zap.String("id", idStr))
		return errors.NewBadRequestError("Invalid TODO ID format")
	}

	var input dto.UpdateTodoInput

	// リクエストボディをバインド
	if err := c.Bind(&input); err != nil {
		logger.Warn("Failed to bind request", zap.Error(err))
		return errors.NewBadRequestError("Invalid request body")
	}

	// バリデーション
	if err := c.Validate(&input); err != nil {
		validationErrs, ok := pkgValidator.GetValidationErrors(err)
		if ok {
			return errors.NewValidationError("Validation failed").WithDetails(map[string]interface{}{
				"errors": validationErrs,
			})
		}
		return errors.NewBadRequestError(err.Error())
	}

	// ユースケース実行
	output, err := h.todoUsecase.UpdateTodo(c.Request().Context(), id, &input)
	if err != nil {
		logger.Error("Failed to update todo", zap.String("id", id.String()), zap.Error(err))
		return errors.ConvertDomainError(err)
	}

	logger.Info("TODO updated successfully", zap.String("id", id.String()))
	return c.JSON(http.StatusOK, output)
}

// DeleteTodo はTODOを削除
// @Summary      Delete a TODO
// @Description  Delete a TODO item (soft delete)
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "TODO ID"
// @Success      204  "No Content"
// @Failure      400  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /todos/{id} [delete]
func (h *TodoHandler) DeleteTodo(c echo.Context) error {
	// パラメータ取得
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		logger.Warn("Invalid TODO ID format", zap.String("id", idStr))
		return errors.NewBadRequestError("Invalid TODO ID format")
	}

	// ユースケース実行
	if err := h.todoUsecase.DeleteTodo(c.Request().Context(), id); err != nil {
		logger.Error("Failed to delete todo", zap.String("id", id.String()), zap.Error(err))
		return errors.ConvertDomainError(err)
	}

	logger.Info("TODO deleted successfully", zap.String("id", id.String()))
	return c.NoContent(http.StatusNoContent)
}

// GetTodoStats はTODO統計情報を取得
// @Summary      Get TODO statistics
// @Description  Get statistics about TODOs (counts by status, priority, overdue)
// @Tags         todos
// @Accept       json
// @Produce      json
// @Success      200  {object}  dto.TodoStatsOutput
// @Failure      500  {object}  map[string]interface{}
// @Router       /todos/stats [get]
func (h *TodoHandler) GetTodoStats(c echo.Context) error {
	// ユースケース実行
	output, err := h.todoUsecase.GetTodoStats(c.Request().Context())
	if err != nil {
		logger.Error("Failed to get todo stats", zap.Error(err))
		return errors.ConvertDomainError(err)
	}

	return c.JSON(http.StatusOK, output)
}

// GetOverdueTodos は期限切れのTODOを取得
// @Summary      Get overdue TODOs
// @Description  Get a list of overdue TODOs
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        limit  query     int  false  "Limit"  default(20)  minimum(1)  maximum(100)
// @Success      200    {object}  []dto.TodoOutput
// @Failure      400    {object}  map[string]interface{}
// @Failure      500    {object}  map[string]interface{}
// @Router       /todos/overdue [get]
func (h *TodoHandler) GetOverdueTodos(c echo.Context) error {
	// クエリパラメータ取得
	limit := 20
	if limitStr := c.QueryParam("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	// ユースケース実行
	output, err := h.todoUsecase.GetOverdueTodos(c.Request().Context(), limit)
	if err != nil {
		logger.Error("Failed to get overdue todos", zap.Error(err))
		return errors.ConvertDomainError(err)
	}

	return c.JSON(http.StatusOK, output)
}
