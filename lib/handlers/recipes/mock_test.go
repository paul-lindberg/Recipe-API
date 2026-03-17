package recipes

import (
	"github.com/SuperNinjaFat/Recipe-API/lib/models"
)

// MockStore houses functions that allow you to implement handler functions for store.RecipeStore for testing.
// Having function fields like this allows overriding them.
// # TODO: Refactor so we take in pointers. Currently this has the issue of being unable to differentiate between "set to nil" vs "not set at all".
type MockStore struct {
	ReturnErr  error
	ReturnData any
}

func (m *MockStore) GetAllRecipes() ([]models.Recipe, error) {
	data, _ := m.ReturnData.([]models.Recipe)
	return data, m.ReturnErr
}

func (m *MockStore) GetRecipe(id int64) (*models.Recipe, error) {
	data, _ := m.ReturnData.(*models.Recipe)
	return data, m.ReturnErr
}

func (m *MockStore) CreateRecipe(name string, description string) (int64, error) {
	data, _ := m.ReturnData.(int64)
	return data, m.ReturnErr
}

func (m *MockStore) UpdateRecipe(id int64, name *string, description *string) (int64, error) {
	data, _ := m.ReturnData.(int64)
	return data, m.ReturnErr
}

func (m *MockStore) DeleteRecipe(id int64) (int64, error) {
	data, _ := m.ReturnData.(int64)
	return data, m.ReturnErr
}
