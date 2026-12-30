package projects

type categoryRequest struct {
	Name string `json:"name"`
}

type categoryResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type adminCategoryResponse struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	ProjectCount int64  `json:"project_count"`
}

func newCategoryResponse(category Category) categoryResponse {
	return categoryResponse{ID: category.ID, Name: category.Name}
}

func newAdminCategoryResponse(usage categoryUsage) adminCategoryResponse {
	return adminCategoryResponse{ID: usage.ID, Name: usage.Name, ProjectCount: usage.ProjectCount}
}
