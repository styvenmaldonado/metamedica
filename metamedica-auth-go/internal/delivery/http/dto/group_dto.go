package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

type CreateGroupReq struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type UpdateGroupReq struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type GroupRes struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewGroupRes(group *model.Group) *GroupRes {
	return &GroupRes{
		ID:          group.ID,
		Name:        group.Name,
		Description: group.Description,
		CreatedAt:   group.CreatedAt,
		UpdatedAt:   group.UpdatedAt,
	}
}

func NewGroupListRes(groups []*model.Group) []*GroupRes {
	res := make([]*GroupRes, len(groups))
	for i, group := range groups {
		res[i] = NewGroupRes(group)
	}
	return res
}
