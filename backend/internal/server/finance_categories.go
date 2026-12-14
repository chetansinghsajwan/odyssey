package server

import (
	"context"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
)

// toAPICategory converts a category to the API's Category.
func toAPICategory(category finance.Category) api.Category {
	return api.Category{Id: category.ID, Name: category.Name, ColorIndex: category.ColorIndex}
}

// toCategoryInput converts the API's CategoryInput to the service's.
func toCategoryInput(body *api.CategoryInput) finance.CategoryInput {
	return finance.CategoryInput{Name: body.Name, ColorIndex: body.ColorIndex}
}

// ListCategories returns the transaction categories of a workspace.
func (s Server) ListCategories(ctx context.Context, request api.ListCategoriesRequestObject) (api.ListCategoriesResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	list, err := s.Finance.ListCategories(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	response := make(api.ListCategories200JSONResponse, len(list))
	for i, category := range list {
		response[i] = toAPICategory(category)
	}

	return response, nil
}

// CreateCategory adds a category to a workspace.
func (s Server) CreateCategory(ctx context.Context, request api.CreateCategoryRequestObject) (api.CreateCategoryResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	category, err := s.Finance.CreateCategory(ctx, request.WorkspaceId, toCategoryInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.CreateCategory201JSONResponse(toAPICategory(category)), nil
}

// UpdateCategory replaces all of a category's fields.
func (s Server) UpdateCategory(ctx context.Context, request api.UpdateCategoryRequestObject) (api.UpdateCategoryResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	category, err := s.Finance.UpdateCategory(ctx, request.WorkspaceId, request.CategoryId, toCategoryInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.UpdateCategory200JSONResponse(toAPICategory(category)), nil
}

// DeleteCategory removes a category. Its transactions and recurring rules become uncategorized
// and its budget is removed.
func (s Server) DeleteCategory(ctx context.Context, request api.DeleteCategoryRequestObject) (api.DeleteCategoryResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	err = s.Finance.DeleteCategory(ctx, request.WorkspaceId, request.CategoryId)
	if err != nil {
		return nil, err
	}

	return api.DeleteCategory204Response{}, nil
}
