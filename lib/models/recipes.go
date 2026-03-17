package models

type RecipeRequestBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type PatchRecipeRequestBody struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

type Recipe struct {
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedOn   string `json:"createdOn"`
}
