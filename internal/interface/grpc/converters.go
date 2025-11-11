package grpc

import (
	"math"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/isurugikeito/todo-app-backend/api/proto"
	"github.com/isurugikeito/todo-app-backend/internal/domain/entity"
	"github.com/isurugikeito/todo-app-backend/internal/usecase/dto"
)

// parseUUID は文字列をUUIDに変換
func parseUUID(id string) (uuid.UUID, error) {
	return uuid.Parse(id)
}

// toDTOCreateTodoInput はgRPCのCreateTodoRequestをDTOのCreateTodoInputに変換
func toDTOCreateTodoInput(req *pb.CreateTodoRequest) *dto.CreateTodoInput {
	input := &dto.CreateTodoInput{
		Title:       req.Title,
		Description: stringPtr(req.Description),
	}

	// ステータスの変換
	status := toEntityTodoStatus(req.Status)
	if status != nil {
		input.Status = status
	}

	// 優先度の変換
	priority := toEntityTodoPriority(req.Priority)
	if priority != nil {
		input.Priority = priority
	}

	// 期限日の変換
	if req.DueDate != nil {
		t := req.DueDate.AsTime()
		input.DueDate = &t
	}

	return input
}

// toDTOUpdateTodoInput はgRPCのUpdateTodoRequestをDTOのUpdateTodoInputに変換
func toDTOUpdateTodoInput(req *pb.UpdateTodoRequest) *dto.UpdateTodoInput {
	input := &dto.UpdateTodoInput{}

	if req.Title != "" {
		input.Title = &req.Title
	}

	if req.Description != "" {
		input.Description = &req.Description
	}

	// ステータスの変換
	status := toEntityTodoStatus(req.Status)
	if status != nil {
		input.Status = status
	}

	// 優先度の変換
	priority := toEntityTodoPriority(req.Priority)
	if priority != nil {
		input.Priority = priority
	}

	// 期限日の変換
	if req.DueDate != nil {
		t := req.DueDate.AsTime()
		input.DueDate = &t
	}

	return input
}

// toDTOListTodosQuery はgRPCのListTodosRequestをDTOのListTodosQueryに変換
func toDTOListTodosQuery(req *pb.ListTodosRequest) *dto.ListTodosQuery {
	query := &dto.ListTodosQuery{}

	// ステータスの変換
	status := toEntityTodoStatus(req.Status)
	if status != nil {
		query.Status = status
	}

	// 優先度の変換
	priority := toEntityTodoPriority(req.Priority)
	if priority != nil {
		query.Priority = priority
	}

	// ソート項目の変換
	if req.SortBy != "" {
		query.SortBy = req.SortBy
	}

	// ソート順の変換
	if req.SortOrder != "" {
		query.SortOrder = req.SortOrder
	}

	// ページネーション
	if req.Limit > 0 {
		query.PageSize = int(req.Limit)
	}
	if req.Offset > 0 {
		// offsetからpageを計算
		if query.PageSize > 0 {
			query.Page = (int(req.Offset) / query.PageSize) + 1
		} else {
			query.Page = 1
		}
	} else {
		query.Page = 1
	}

	return query
}

// toEntityTodoStatus はgRPCのTodoStatusをドメインのTodoStatusに変換
func toEntityTodoStatus(status pb.TodoStatus) *entity.TodoStatus {
	switch status {
	case pb.TodoStatus_TODO:
		s := entity.TodoStatusTodo
		return &s
	case pb.TodoStatus_IN_PROGRESS:
		s := entity.TodoStatusInProgress
		return &s
	case pb.TodoStatus_DONE:
		s := entity.TodoStatusDone
		return &s
	default:
		return nil
	}
}

// toEntityTodoPriority はgRPCのTodoPriorityをドメインのTodoPriorityに変換
func toEntityTodoPriority(priority pb.TodoPriority) *entity.TodoPriority {
	switch priority {
	case pb.TodoPriority_LOW:
		p := entity.TodoPriorityLow
		return &p
	case pb.TodoPriority_MEDIUM:
		p := entity.TodoPriorityMedium
		return &p
	case pb.TodoPriority_HIGH:
		p := entity.TodoPriorityHigh
		return &p
	default:
		return nil
	}
}

// toGRPCTodoStatus はドメインのTodoStatusをgRPCのTodoStatusに変換
func toGRPCTodoStatus(status entity.TodoStatus) pb.TodoStatus {
	switch status {
	case entity.TodoStatusTodo:
		return pb.TodoStatus_TODO
	case entity.TodoStatusInProgress:
		return pb.TodoStatus_IN_PROGRESS
	case entity.TodoStatusDone:
		return pb.TodoStatus_DONE
	default:
		return pb.TodoStatus_TODO
	}
}

// toGRPCTodoPriority はドメインのTodoPriorityをgRPCのTodoPriorityに変換
func toGRPCTodoPriority(priority entity.TodoPriority) pb.TodoPriority {
	switch priority {
	case entity.TodoPriorityLow:
		return pb.TodoPriority_LOW
	case entity.TodoPriorityMedium:
		return pb.TodoPriority_MEDIUM
	case entity.TodoPriorityHigh:
		return pb.TodoPriority_HIGH
	default:
		return pb.TodoPriority_MEDIUM
	}
}

// toGRPCTodoResponse はDTOのTodoOutputをgRPCのTodoResponseに変換
func toGRPCTodoResponse(output *dto.TodoOutput) *pb.TodoResponse {
	resp := &pb.TodoResponse{
		Id:        output.ID.String(),
		Title:     output.Title,
		Status:    toGRPCTodoStatus(output.Status),
		Priority:  toGRPCTodoPriority(output.Priority),
		CreatedAt: timestamppb.New(output.CreatedAt),
		UpdatedAt: timestamppb.New(output.UpdatedAt),
	}

	if output.Description != nil {
		resp.Description = *output.Description
	}

	if output.DueDate != nil {
		resp.DueDate = timestamppb.New(*output.DueDate)
	}

	return resp
}

// toGRPCListTodosResponse はDTOのTodoListOutputをgRPCのListTodosResponseに変換
func toGRPCListTodosResponse(output *dto.TodoListOutput) *pb.ListTodosResponse {
	items := make([]*pb.TodoResponse, len(output.Items))
	for i, item := range output.Items {
		items[i] = toGRPCTodoResponse(item)
	}

	return &pb.ListTodosResponse{
		Items:      items,
		Total:      output.Total,
		Page:       int32(output.Page),
		PageSize:   int32(output.PageSize),
		TotalPages: int32(output.TotalPages),
	}
}

// toGRPCStatsResponse はDTOのTodoStatsOutputをgRPCのStatsResponseに変換
func toGRPCStatsResponse(output *dto.TodoStatsOutput) *pb.StatsResponse {
	// ステータス別集計
	countByStatus := &pb.StatusCount{
		Todo:       output.CountByStatus[entity.TodoStatusTodo],
		InProgress: output.CountByStatus[entity.TodoStatusInProgress],
		Done:       output.CountByStatus[entity.TodoStatusDone],
	}

	// 優先度別集計
	countByPriority := &pb.PriorityCount{
		Low:    output.CountByPriority[entity.TodoPriorityLow],
		Medium: output.CountByPriority[entity.TodoPriorityMedium],
		High:   output.CountByPriority[entity.TodoPriorityHigh],
	}

	return &pb.StatsResponse{
		TotalCount:      output.TotalCount,
		CountByStatus:   countByStatus,
		CountByPriority: countByPriority,
		OverdueCount:    output.OverdueCount,
	}
}

// toGRPCOverdueTodosResponse はDTOのTodoOutputスライスをgRPCのListTodosResponseに変換
func toGRPCOverdueTodosResponse(outputs []*dto.TodoOutput) *pb.ListTodosResponse {
	items := make([]*pb.TodoResponse, len(outputs))
	for i, output := range outputs {
		items[i] = toGRPCTodoResponse(output)
	}

	total := int64(len(outputs))
	totalPages := int32(math.Ceil(float64(total) / float64(len(outputs))))
	if totalPages == 0 {
		totalPages = 1
	}

	return &pb.ListTodosResponse{
		Items:      items,
		Total:      total,
		Page:       1,
		PageSize:   int32(len(outputs)),
		TotalPages: totalPages,
	}
}

// stringPtr は文字列のポインタを返す
func stringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

