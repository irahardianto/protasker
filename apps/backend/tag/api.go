package tag

import (
	"context"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
    // Svc is local
)

type CreateTagParams struct {
    Name string `json:"name"`
    Color string `json:"color"`
}

type TagResponse struct {
    ID string `json:"id"`
    Name string `json:"name"`
    Color string `json:"color"`
}

type ListTagsResponse struct {
    Tags []*TagResponse `json:"tags"`
}

//encore:api auth method=POST path=/tags
func Create(ctx context.Context, params *CreateTagParams) (*TagResponse, error) {
    userID, ok := auth.UserID()
    if !ok {
        return nil, &errs.Error{Code: errs.Unauthenticated, Message: "unauthenticated"}
    }
    
    t, err := Svc.Create(ctx, string(userID), params.Name, params.Color)
    if err != nil {
        return nil, err
    }
    
    return &TagResponse{
        ID: t.ID,
        Name: t.Name,
        Color: t.Color,
    }, nil
}

//encore:api auth method=GET path=/tags
func List(ctx context.Context) (*ListTagsResponse, error) {
    userID, ok := auth.UserID()
    if !ok {
        return nil, &errs.Error{Code: errs.Unauthenticated, Message: "unauthenticated"}
    }
    
    tags, err := Svc.List(ctx, string(userID))
    if err != nil {
        return nil, err
    }
    
    res := &ListTagsResponse{Tags: make([]*TagResponse, len(tags))}
    for i, t := range tags {
        res.Tags[i] = &TagResponse{
            ID: t.ID,
            Name: t.Name,
            Color: t.Color,
        }
    }
    return res, nil
}
