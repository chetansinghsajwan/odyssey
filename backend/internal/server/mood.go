package server

import (
	"context"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/mood"
)

// toAPIMoodEntry converts a mood entry to the API's MoodEntry.
func toAPIMoodEntry(entry mood.Entry) api.MoodEntry {
	return api.MoodEntry{
		Id:        entry.ID,
		Level:     entry.Level,
		Note:      entry.Note,
		LoggedAt:  entry.LoggedAt,
		UpdatedAt: entry.UpdatedAt,
	}
}

// toMoodInput converts the API's MoodEntryInput to the service's. A note the client left out is
// empty.
func toMoodInput(body *api.MoodEntryInput) mood.EntryInput {
	in := mood.EntryInput{Level: body.Level, LoggedAt: body.LoggedAt}

	if body.Note != nil {
		in.Note = *body.Note
	}

	return in
}

// ListMoodEntries returns the signed-in user's mood entries, the newest first.
func (s Server) ListMoodEntries(ctx context.Context, request api.ListMoodEntriesRequestObject) (api.ListMoodEntriesResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "list-mood-entries")
	if err != nil {
		return nil, err
	}

	list, err := s.Mood.List(ctx, request.WorkspaceId, userID, request.Params.From, request.Params.To)
	if err != nil {
		return nil, err
	}

	response := make(api.ListMoodEntries200JSONResponse, len(list))
	for i, entry := range list {
		response[i] = toAPIMoodEntry(entry)
	}

	return response, nil
}

// CreateMoodEntry logs a mood for the signed-in user.
func (s Server) CreateMoodEntry(ctx context.Context, request api.CreateMoodEntryRequestObject) (api.CreateMoodEntryResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "create-mood-entry")
	if err != nil {
		return nil, err
	}

	entry, err := s.Mood.Create(ctx, request.WorkspaceId, userID, toMoodInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.CreateMoodEntry201JSONResponse(toAPIMoodEntry(entry)), nil
}

// UpdateMoodEntry replaces one of the signed-in user's mood entries.
func (s Server) UpdateMoodEntry(ctx context.Context, request api.UpdateMoodEntryRequestObject) (api.UpdateMoodEntryResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "update-mood-entry")
	if err != nil {
		return nil, err
	}

	entry, err := s.Mood.Update(ctx, request.WorkspaceId, userID, request.EntryId, toMoodInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.UpdateMoodEntry200JSONResponse(toAPIMoodEntry(entry)), nil
}

// DeleteMoodEntry removes one of the signed-in user's mood entries.
func (s Server) DeleteMoodEntry(ctx context.Context, request api.DeleteMoodEntryRequestObject) (api.DeleteMoodEntryResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "delete-mood-entry")
	if err != nil {
		return nil, err
	}

	err = s.Mood.Delete(ctx, request.WorkspaceId, userID, request.EntryId)
	if err != nil {
		return nil, err
	}

	return api.DeleteMoodEntry204Response{}, nil
}
