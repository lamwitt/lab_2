package dto

type CreatePublisherDTO struct {
	Name    string `json:"name"    binding:"required,min=1,max=255"`
	Country string `json:"country" binding:"omitempty,max=255"`
}

type UpdatePublisherDTO struct {
	Name    string `json:"name"    binding:"required,min=1,max=255"`
	Country string `json:"country" binding:"omitempty,max=255"`
}

type PatchPublisherDTO struct {
	Name    *string `json:"name"    binding:"omitempty,min=1,max=255"`
	Country *string `json:"country" binding:"omitempty,max=255"`
}
