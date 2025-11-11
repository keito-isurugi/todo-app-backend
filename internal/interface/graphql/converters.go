package graphql

import (
	"github.com/isurugikeito/todo-app-backend/internal/domain/entity"
	"github.com/isurugikeito/todo-app-backend/internal/domain/repository"
	"github.com/isurugikeito/todo-app-backend/internal/usecase/dto"
)

// toEntityTodoStatus はGraphQLのTodoStatusをドメインのTodoStatusに変換
func toEntityTodoStatus(status *TodoStatus) *entity.TodoStatus {
	if status == nil {
		return nil
	}
	es := entity.TodoStatus(*status)
	return &es
}

// toEntityTodoPriority はGraphQLのTodoPriorityをドメインのTodoPriorityに変換
func toEntityTodoPriority(priority *TodoPriority) *entity.TodoPriority {
	if priority == nil {
		return nil
	}
	ep := entity.TodoPriority(*priority)
	return &ep
}

// toGraphQLTodoStatus はドメインのTodoStatusをGraphQLのTodoStatusに変換
func toGraphQLTodoStatus(status entity.TodoStatus) TodoStatus {
	return TodoStatus(status)
}

// toGraphQLTodoPriority はドメインのTodoPriorityをGraphQLのTodoPriorityに変換
func toGraphQLTodoPriority(priority entity.TodoPriority) TodoPriority {
	return TodoPriority(priority)
}

// toDTOCreateTodoInput はGraphQLのCreateTodoInputをDTOのCreateTodoInputに変換
func toDTOCreateTodoInput(input CreateTodoInput) *dto.CreateTodoInput {
	return &dto.CreateTodoInput{
		Title:       input.Title,
		Description: input.Description,
		Status:      toEntityTodoStatus(input.Status),
		Priority:    toEntityTodoPriority(input.Priority),
		DueDate:     input.DueDate,
	}
}

// toDTOUpdateTodoInput はGraphQLのUpdateTodoInputをDTOのUpdateTodoInputに変換
func toDTOUpdateTodoInput(input UpdateTodoInput) *dto.UpdateTodoInput {
	var status *entity.TodoStatus
	if input.Status != nil {
		s := toEntityTodoStatus(input.Status)
		status = s
	}

	var priority *entity.TodoPriority
	if input.Priority != nil {
		p := toEntityTodoPriority(input.Priority)
		priority = p
	}

	return &dto.UpdateTodoInput{
		Title:       input.Title,
		Description: input.Description,
		Status:      status,
		Priority:    priority,
		DueDate:     input.DueDate,
	}
}

// toDTOListTodosQuery はGraphQLのTodoFilterInputをDTOのListTodosQueryに変換
func toDTOListTodosQuery(filter *TodoFilterInput) *dto.ListTodosQuery {
	if filter == nil {
		return &dto.ListTodosQuery{}
	}

	query := &dto.ListTodosQuery{
		Status:   toEntityTodoStatus(filter.Status),
		Priority: toEntityTodoPriority(filter.Priority),
	}

	// ソート項目の変換
	if filter.SortBy != nil {
		switch *filter.SortBy {
		case TodoSortFieldCreatedAt:
			query.SortBy = repository.SortByCreatedAt
		case TodoSortFieldUpdatedAt:
			query.SortBy = repository.SortByUpdatedAt
		case TodoSortFieldDueDate:
			query.SortBy = repository.SortByDueDate
		case TodoSortFieldPriority:
			query.SortBy = repository.SortByPriority
		}
	}

	// ソート順の変換
	if filter.SortOrder != nil {
		switch *filter.SortOrder {
		case SortOrderAsc:
			query.SortOrder = repository.SortOrderAsc
		case SortOrderDesc:
			query.SortOrder = repository.SortOrderDesc
		}
	}

	// ページネーション
	if filter.Limit != nil {
		query.PageSize = *filter.Limit
	}
	if filter.Offset != nil {
		// offsetからpageを計算
		if query.PageSize > 0 {
			query.Page = (*filter.Offset / query.PageSize) + 1
		} else {
			query.Page = 1
		}
	} else {
		// offsetが指定されていない場合はpage=1
		query.Page = 1
	}

	return query
}

// toGraphQLTodo はDTOのTodoOutputをGraphQLのTodoに変換
func toGraphQLTodo(output *dto.TodoOutput) *Todo {
	return &Todo{
		ID:          output.ID.String(),
		Title:       output.Title,
		Description: output.Description,
		Status:      toGraphQLTodoStatus(output.Status),
		Priority:    toGraphQLTodoPriority(output.Priority),
		DueDate:     output.DueDate,
		CreatedAt:   output.CreatedAt,
		UpdatedAt:   output.UpdatedAt,
	}
}

// toGraphQLTodos はDTOのTodoOutputスライスをGraphQLのTodoスライスに変換
func toGraphQLTodos(outputs []*dto.TodoOutput) []*Todo {
	todos := make([]*Todo, len(outputs))
	for i, output := range outputs {
		todos[i] = toGraphQLTodo(output)
	}
	return todos
}

// toGraphQLTodoConnection はDTOのTodoListOutputをGraphQLのTodoConnectionに変換
func toGraphQLTodoConnection(output *dto.TodoListOutput) *TodoConnection {
	return &TodoConnection{
		Items:      toGraphQLTodos(output.Items),
		Total:      int(output.Total),
		Page:       output.Page,
		PageSize:   output.PageSize,
		TotalPages: output.TotalPages,
	}
}

// toGraphQLTodoStats はDTOのTodoStatsOutputをGraphQLのTodoStatsに変換
func toGraphQLTodoStats(output *dto.TodoStatsOutput) *TodoStats {
	// ステータス別集計
	countByStatus := &StatusCount{
		Todo:       int(output.CountByStatus[entity.TodoStatusTodo]),
		InProgress: int(output.CountByStatus[entity.TodoStatusInProgress]),
		Done:       int(output.CountByStatus[entity.TodoStatusDone]),
	}

	// 優先度別集計
	countByPriority := &PriorityCount{
		Low:    int(output.CountByPriority[entity.TodoPriorityLow]),
		Medium: int(output.CountByPriority[entity.TodoPriorityMedium]),
		High:   int(output.CountByPriority[entity.TodoPriorityHigh]),
	}

	return &TodoStats{
		TotalCount:      int(output.TotalCount),
		CountByStatus:   countByStatus,
		CountByPriority: countByPriority,
		OverdueCount:    int(output.OverdueCount),
	}
}

