package task

import (
	"context"
	"time"

	"encore.app/task/domain"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
)

type CreateTaskParams struct {
	Title  string  `json:"title"`
	ListID *string `json:"list_id"`
}

type TaskResponse struct {
	ID          string            `json:"id"`
	UserID      string            `json:"user_id"`
	ListID      *string           `json:"list_id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      string            `json:"status"`
	Priority    int               `json:"priority"`
	DueDate     *time.Time        `json:"due_date"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type ListTasksResponse struct {
	Tasks []*TaskResponse `json:"tasks"`
}

//encore:api auth method=POST path=/tasks
func Create(ctx context.Context, params *CreateTaskParams) (*TaskResponse, error) {
	userID, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "unauthenticated"}
	}
	
	t, err := svc.Create(ctx, string(userID), params.Title, params.ListID)
	if err != nil {
		return nil, err
	}
	return mapTask(t), nil
}

//encore:api auth method=GET path=/tasks
func List(ctx context.Context) (*ListTasksResponse, error) {
	userID, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "unauthenticated"}
	}

	tasks, err := svc.List(ctx, string(userID))
	if err != nil {
		return nil, err
	}
	
	res := &ListTasksResponse{Tasks: make([]*TaskResponse, len(tasks))}
	for i, t := range tasks {
		res.Tasks[i] = mapTask(t)
	}
	return res, nil
}

type SearchTasksParams struct {
	Query string `query:"q"`
}

//encore:api auth method=GET path=/tasks/search
func Search(ctx context.Context, params *SearchTasksParams) (*ListTasksResponse, error) {
	userID, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "unauthenticated"}
	}

	tasks, err := svc.Search(ctx, string(userID), params.Query)
	if err != nil {
		return nil, err
	}
	
	res := &ListTasksResponse{Tasks: make([]*TaskResponse, len(tasks))}
	for i, t := range tasks {
		res.Tasks[i] = mapTask(t)
	}
	return res, nil
}

type UpdateTaskParams struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	Status      *string    `json:"status"`
	Priority    *int       `json:"priority"`
	DueDate     *time.Time `json:"due_date"`
	TagIDs      []string   `json:"tag_ids"`
}

//encore:api auth method=PATCH path=/tasks/:id
func Update(ctx context.Context, id string, params *UpdateTaskParams) error {
	userID, ok := auth.UserID()
	if !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "unauthenticated"}
	}

	return svc.Update(ctx, string(userID), id, params)
}

func mapTask(t *domain.Task) *TaskResponse {

	return &TaskResponse{

		ID:          t.ID,

		UserID:      t.UserID,

		ListID:      t.ListID,

		Title:       t.Title,

		Description: t.Description,

		Status:      string(t.Status),

		Priority:    t.Priority,

		DueDate:     t.DueDate,

		CreatedAt:   t.CreatedAt,

		UpdatedAt:   t.UpdatedAt,

	}

}
