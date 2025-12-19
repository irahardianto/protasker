package list

import (
	"context"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
    // "encore.app/list" // Svc is local now
)

type CreateListParams struct {
    Title string `json:"title"`
}

type ListResponse struct {
    ID string `json:"id"`
    Title string `json:"title"`
    Color string `json:"color"`
}

type ListListResponse struct {
    Lists []*ListResponse `json:"lists"`
}

//encore:api auth method=POST path=/lists
func Create(ctx context.Context, params *CreateListParams) (*ListResponse, error) {
    userID, ok := auth.UserID()
    if !ok {
        return nil, &errs.Error{Code: errs.Unauthenticated, Message: "unauthenticated"}
    }
    
    l, err := Svc.Create(ctx, string(userID), params.Title)
    if err != nil {
        return nil, err
    }
    
    return &ListResponse{
        ID: l.ID,
        Title: l.Title,
        Color: l.Color,
    }, nil
}

//encore:api auth method=GET path=/lists
func List(ctx context.Context) (*ListListResponse, error) {
    userID, ok := auth.UserID()
    if !ok {
        return nil, &errs.Error{Code: errs.Unauthenticated, Message: "unauthenticated"}
    }
    
    lists, err := Svc.List(ctx, string(userID))
    if err != nil {
        return nil, err
    }
    
    res := &ListListResponse{Lists: make([]*ListResponse, len(lists))}
    for i, l := range lists {
        res.Lists[i] = &ListResponse{
            ID: l.ID,
            Title: l.Title,
            Color: l.Color,
        }
    }
    return res, nil
}

//encore:api auth method=DELETE path=/lists/:id
func Delete(ctx context.Context, id string) error {
    _, ok := auth.UserID()
    if !ok {
        return &errs.Error{Code: errs.Unauthenticated, Message: "unauthenticated"}
    }
    
    return Svc.Delete(ctx, id)
}
