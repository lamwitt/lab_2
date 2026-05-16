package dto

type CreateGenreDTO struct {
	Name        string `json:"name"        binding:"required,min=1,max=255"`
	Description string `json:"description"`
}

type UpdateGenreDTO struct {
	Name        string `json:"name"        binding:"required,min=1,max=255"`
	Description string `json:"description"`
}

type PatchGenreDTO struct {
	Name        *string `json:"name"        binding:"omitempty,min=1,max=255"`
	Description *string `json:"description"`
}
