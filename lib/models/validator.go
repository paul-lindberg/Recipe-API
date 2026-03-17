package models

type Validator interface {
	Validate() string
}

func requireNotBlank(parameterName string, parameterValue string) string {
	if parameterValue == "" {
		return parameterName + " is required and needs to not be empty"
	}
	return ""
}

func (r *RecipeRequestBody) Validate() string {
	if errMsg := requireNotBlank("Name", r.Name); errMsg != "" {
		return errMsg
	}
	if errMsg := requireNotBlank("Description", r.Description); errMsg != "" {
		return errMsg
	}
	return ""
}

func (p *PatchRecipeRequestBody) Validate() string {
	//All fields are optional
	//However, if specified, a field can't be submitted as blank
	//ie; ""
	if p.Name != nil && *p.Name == "" {
		return requireNotBlank("Name", "")
	}
	if p.Description != nil && *p.Description == "" {
		return requireNotBlank("Description", "")
	}
	return ""
}
