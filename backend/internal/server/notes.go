package server

import (
	"context"
	"errors"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/notes"
)

// toAPINote converts a note to the API's Note.
func toAPINote(note notes.Note) api.Note {
	return api.Note{
		Id:        note.ID,
		Body:      note.Body,
		NotedAt:   note.NotedAt,
		CreatedAt: note.CreatedAt,
		UpdatedAt: note.UpdatedAt,
	}
}

// ListNotes returns the signed-in user's notes of a workspace, the newest first.
func (s Server) ListNotes(ctx context.Context, request api.ListNotesRequestObject) (api.ListNotesResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	user, ok := currentUser(ctx)
	if !ok {
		return nil, errors.New("list-notes ran without a user in the context")
	}

	list, err := s.Notes.List(ctx, request.WorkspaceId, user.ID, request.Params.From, request.Params.To)
	if err != nil {
		return nil, err
	}

	response := make(api.ListNotes200JSONResponse, len(list))
	for i, note := range list {
		response[i] = toAPINote(note)
	}

	return response, nil
}

// CreateNote writes a note for the signed-in user.
func (s Server) CreateNote(ctx context.Context, request api.CreateNoteRequestObject) (api.CreateNoteResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	user, ok := currentUser(ctx)
	if !ok {
		return nil, errors.New("create-note ran without a user in the context")
	}

	note, err := s.Notes.Create(ctx, request.WorkspaceId, user.ID, notes.NoteInput{
		Body:    request.Body.Body,
		NotedAt: request.Body.NotedAt,
	})
	if err != nil {
		return nil, err
	}

	return api.CreateNote201JSONResponse(toAPINote(note)), nil
}

// UpdateNote replaces the text and time of one of the signed-in user's notes.
func (s Server) UpdateNote(ctx context.Context, request api.UpdateNoteRequestObject) (api.UpdateNoteResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	user, ok := currentUser(ctx)
	if !ok {
		return nil, errors.New("update-note ran without a user in the context")
	}

	note, err := s.Notes.Update(ctx, request.WorkspaceId, user.ID, request.NoteId, notes.NoteInput{
		Body:    request.Body.Body,
		NotedAt: request.Body.NotedAt,
	})
	if err != nil {
		return nil, err
	}

	return api.UpdateNote200JSONResponse(toAPINote(note)), nil
}

// DeleteNote removes one of the signed-in user's notes.
func (s Server) DeleteNote(ctx context.Context, request api.DeleteNoteRequestObject) (api.DeleteNoteResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	user, ok := currentUser(ctx)
	if !ok {
		return nil, errors.New("delete-note ran without a user in the context")
	}

	err = s.Notes.Delete(ctx, request.WorkspaceId, user.ID, request.NoteId)
	if err != nil {
		return nil, err
	}

	return api.DeleteNote204Response{}, nil
}
