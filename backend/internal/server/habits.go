package server

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/habits"
)

// toAPIHabit converts a habit to the API's Habit.
func toAPIHabit(habit habits.Habit) api.Habit {
	doneOn := make([]openapi_types.Date, len(habit.DoneOn))
	for i, day := range habit.DoneOn {
		doneOn[i] = openapi_types.Date{Time: day}
	}

	return api.Habit{Id: habit.ID, Name: habit.Name, DoneOn: doneOn, CreatedAt: habit.CreatedAt}
}

// ListHabits returns the signed-in user's habits with the days each was done in the range.
func (s Server) ListHabits(ctx context.Context, request api.ListHabitsRequestObject) (api.ListHabitsResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "list-habits")
	if err != nil {
		return nil, err
	}

	list, err := s.Habits.List(ctx, request.WorkspaceId, userID, request.Params.From.Time, request.Params.To.Time)
	if err != nil {
		return nil, err
	}

	response := make(api.ListHabits200JSONResponse, len(list))
	for i, habit := range list {
		response[i] = toAPIHabit(habit)
	}

	return response, nil
}

// CreateHabit adds a habit for the signed-in user.
func (s Server) CreateHabit(ctx context.Context, request api.CreateHabitRequestObject) (api.CreateHabitResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "create-habit")
	if err != nil {
		return nil, err
	}

	habit, err := s.Habits.Create(ctx, request.WorkspaceId, userID, request.Body.Name)
	if err != nil {
		return nil, err
	}

	return api.CreateHabit201JSONResponse(toAPIHabit(habit)), nil
}

// RenameHabit changes the name of one of the signed-in user's habits.
func (s Server) RenameHabit(ctx context.Context, request api.RenameHabitRequestObject) (api.RenameHabitResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "rename-habit")
	if err != nil {
		return nil, err
	}

	err = s.Habits.Rename(ctx, request.WorkspaceId, userID, request.HabitId, request.Body.Name)
	if err != nil {
		return nil, err
	}

	return api.RenameHabit204Response{}, nil
}

// DeleteHabit removes one of the signed-in user's habits.
func (s Server) DeleteHabit(ctx context.Context, request api.DeleteHabitRequestObject) (api.DeleteHabitResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "delete-habit")
	if err != nil {
		return nil, err
	}

	err = s.Habits.Delete(ctx, request.WorkspaceId, userID, request.HabitId)
	if err != nil {
		return nil, err
	}

	return api.DeleteHabit204Response{}, nil
}

// TickHabit marks one of the signed-in user's habits as done on a day.
func (s Server) TickHabit(ctx context.Context, request api.TickHabitRequestObject) (api.TickHabitResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "tick-habit")
	if err != nil {
		return nil, err
	}

	err = s.Habits.Tick(ctx, request.WorkspaceId, userID, request.HabitId, request.Day.Time)
	if err != nil {
		return nil, err
	}

	return api.TickHabit204Response{}, nil
}

// UntickHabit removes the done mark of one of the signed-in user's habits on a day.
func (s Server) UntickHabit(ctx context.Context, request api.UntickHabitRequestObject) (api.UntickHabitResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	userID, err := currentUserID(ctx, "untick-habit")
	if err != nil {
		return nil, err
	}

	err = s.Habits.Untick(ctx, request.WorkspaceId, userID, request.HabitId, request.Day.Time)
	if err != nil {
		return nil, err
	}

	return api.UntickHabit204Response{}, nil
}
