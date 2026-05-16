package dto

type CreateAuthorDTO struct {
	Name      string `json:"name"      binding:"required,min=1,max=255"`
	Biography string `json:"biography"`
}

type UpdateAuthorDTO struct {
	Name      string `json:"name"      binding:"required,min=1,max=255"`
	Biography string `json:"biography"`
}

type PatchAuthorDTO struct {
	Name      *string `json:"name"      binding:"omitempty,min=1,max=255"`
	Biography *string `json:"biography"`
}
