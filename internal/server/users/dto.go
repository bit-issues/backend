package users

import (
	"time"

	"github.com/bit-issues/backend/internal/server/dto"
	"github.com/bit-issues/backend/internal/users"
	"github.com/samber/lo"
)

const (
	defaultLimit = 20
)

// ListFilter represents query parameters for filtering users.
//
//	@Description	Query parameters for filtering and paginating users list.
type ListFilter struct {
	Status *users.Status `query:"status" validate:"omitempty,oneof=pending active blocked" enums:"pending,active,blocked"`
	Role   *users.Role   `query:"role"   validate:"omitempty,oneof=admin user support"     enums:"admin,user,support"`
	Limit  int           `query:"limit"  validate:"min=1,max=100"                                                         default:"20"`
	Offset int           `query:"offset" validate:"min=0"                                                                 default:"0"`
}

// UpdateRequest represents admin request to update user status/role.
//
//	@Description	Admin can update user status (active/blocked/pending) and role (admin/user/support).
type UpdateRequest struct {
	Status *users.Status `json:"status,omitempty" validate:"omitempty,oneof=pending active blocked" enums:"pending,active,blocked"`
	Role   *users.Role   `json:"role,omitempty"   validate:"omitempty,oneof=admin user support"     enums:"admin,user,support"`
}

// GetResponse represents user data in admin responses (without password).
//
//	@Description	User data returned in admin API responses (password excluded).
type GetResponse struct {
	ID        int64        `json:"id"         example:"42"`
	Email     string       `json:"email"      example:"user@example.com"`
	Name      string       `json:"name"       example:"user"`
	Role      users.Role   `json:"role"       example:"user"                 enums:"admin,user,support"`
	Status    users.Status `json:"status"     example:"active"               enums:"pending,active,blocked"`
	CreatedAt time.Time    `json:"created_at" example:"2026-04-06T10:00:00Z"`
	UpdatedAt time.Time    `json:"updated_at" example:"2026-04-06T10:00:00Z"`
}

// ListResponse represents paginated list of users.
//
//	@Description	Paginated response containing users list and total count.
type ListResponse struct {
	Items []GetResponse `json:"items"`
	Total int           `json:"total" example:"42"`
}

// SearchQuery represents query parameters for searching users by name.
type SearchQuery struct {
	dto.PaginationQuery

	Query string `query:"query" validate:"required,min=1,max=255"`
}

func defaultSearchQuery() SearchQuery {
	return SearchQuery{
		PaginationQuery: dto.PaginationQuery{
			Limit:  defaultLimit,
			Offset: 0,
		},

		Query: "",
	}
}

func defaultListFilter() ListFilter {
	return ListFilter{
		Status: nil,
		Role:   nil,
		Limit:  defaultLimit,
		Offset: 0,
	}
}

// toGetResponse converts domain User to admin UserResponse.
func toGetResponse(u *users.User) GetResponse {
	return GetResponse{
		ID:        u.ID,
		Email:     u.Email,
		Name:      u.Name,
		Role:      u.Role,
		Status:    u.Status,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

func toListResponse(items []users.User, total int) ListResponse {
	return ListResponse{
		Items: lo.Map(items, func(u users.User, _ int) GetResponse { return toGetResponse(&u) }),
		Total: total,
	}
}
