package server

import (
	"context"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/timeentries"
)

// toAPITimeEntry converts a time entry to the API's TimeEntry.
func toAPITimeEntry(entry timeentries.Entry) api.TimeEntry {
	return api.TimeEntry{
		Id:              entry.ID,
		TaskId:          entry.TaskID,
		ProjectId:       entry.ProjectID,
		Description:     entry.Description,
		StartedAt:       entry.StartedAt,
		DurationSeconds: entry.DurationSeconds,
		IsRunning:       entry.IsRunning,
		PausedAt:        entry.PausedAt,
		PausedSeconds:   entry.PausedSeconds,
		CreatedAt:       entry.CreatedAt,
		UpdatedAt:       entry.UpdatedAt,
	}
}

// toEntryInput converts the API's TimeEntryInput to a timeentries.EntryInput.
func toEntryInput(body *api.TimeEntryInput) timeentries.EntryInput {
	description := ""
	if body.Description != nil {
		description = *body.Description
	}

	return timeentries.EntryInput{
		TaskID:          body.TaskId,
		ProjectID:       body.ProjectId,
		Description:     description,
		StartedAt:       body.StartedAt,
		DurationSeconds: body.DurationSeconds,
	}
}

// ListTimeEntries returns the signed-in user's time entries of a workspace, the newest first.
func (s Server) ListTimeEntries(ctx context.Context, request api.ListTimeEntriesRequestObject) (api.ListTimeEntriesResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "list-time-entries")
	if err != nil {
		return nil, err
	}

	list, err := s.TimeEntries.List(ctx, request.WorkspaceId, userID, request.Params.From, request.Params.To)
	if err != nil {
		return nil, err
	}

	response := make(api.ListTimeEntries200JSONResponse, len(list))
	for i, entry := range list {
		response[i] = toAPITimeEntry(entry)
	}

	return response, nil
}

// CreateTimeEntry adds a finished entry for the signed-in user.
func (s Server) CreateTimeEntry(ctx context.Context, request api.CreateTimeEntryRequestObject) (api.CreateTimeEntryResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "create-time-entry")
	if err != nil {
		return nil, err
	}

	entry, err := s.TimeEntries.Create(ctx, request.WorkspaceId, userID, toEntryInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.CreateTimeEntry201JSONResponse(toAPITimeEntry(entry)), nil
}

// StartTimer starts a new timer for the signed-in user.
func (s Server) StartTimer(ctx context.Context, request api.StartTimerRequestObject) (api.StartTimerResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "start-timer")
	if err != nil {
		return nil, err
	}

	input := timeentries.StartInput{TaskID: request.Body.TaskId, ProjectID: request.Body.ProjectId}
	if request.Body.Description != nil {
		input.Description = *request.Body.Description
	}

	entry, err := s.TimeEntries.Start(ctx, request.WorkspaceId, userID, input)
	if err != nil {
		return nil, err
	}

	return api.StartTimer201JSONResponse(toAPITimeEntry(entry)), nil
}

// StopTimer stops one of the signed-in user's running timers.
func (s Server) StopTimer(ctx context.Context, request api.StopTimerRequestObject) (api.StopTimerResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "stop-timer")
	if err != nil {
		return nil, err
	}

	entry, err := s.TimeEntries.Stop(ctx, request.WorkspaceId, userID, request.EntryId)
	if err != nil {
		return nil, err
	}

	return api.StopTimer200JSONResponse(toAPITimeEntry(entry)), nil
}

// PauseTimer pauses one of the signed-in user's running timers.
func (s Server) PauseTimer(ctx context.Context, request api.PauseTimerRequestObject) (api.PauseTimerResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "pause-timer")
	if err != nil {
		return nil, err
	}

	entry, err := s.TimeEntries.Pause(ctx, request.WorkspaceId, userID, request.EntryId)
	if err != nil {
		return nil, err
	}

	return api.PauseTimer200JSONResponse(toAPITimeEntry(entry)), nil
}

// ResumeTimer resumes one of the signed-in user's paused timers.
func (s Server) ResumeTimer(ctx context.Context, request api.ResumeTimerRequestObject) (api.ResumeTimerResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "resume-timer")
	if err != nil {
		return nil, err
	}

	entry, err := s.TimeEntries.Resume(ctx, request.WorkspaceId, userID, request.EntryId)
	if err != nil {
		return nil, err
	}

	return api.ResumeTimer200JSONResponse(toAPITimeEntry(entry)), nil
}

// UpdateTimeEntry replaces one of the signed-in user's finished entries.
func (s Server) UpdateTimeEntry(ctx context.Context, request api.UpdateTimeEntryRequestObject) (api.UpdateTimeEntryResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "update-time-entry")
	if err != nil {
		return nil, err
	}

	entry, err := s.TimeEntries.Update(ctx, request.WorkspaceId, userID, request.EntryId, toEntryInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.UpdateTimeEntry200JSONResponse(toAPITimeEntry(entry)), nil
}

// DeleteTimeEntry removes one of the signed-in user's entries.
func (s Server) DeleteTimeEntry(ctx context.Context, request api.DeleteTimeEntryRequestObject) (api.DeleteTimeEntryResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "delete-time-entry")
	if err != nil {
		return nil, err
	}

	err = s.TimeEntries.Delete(ctx, request.WorkspaceId, userID, request.EntryId)
	if err != nil {
		return nil, err
	}

	return api.DeleteTimeEntry204Response{}, nil
}
