// Package workspaces creates workspaces and tells who belongs to them. Every record in Odyssey
// belongs to a workspace.
package workspaces

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Workspace is a space that owns tasks, time entries and transactions. A personal workspace has
// one member, and a team workspace has many.
type Workspace struct {
	// ID is the workspace's primary key.
	ID uuid.UUID

	// Name is the name shown to its members.
	Name string

	// IsPersonal is true for the workspace every user gets at sign-up.
	IsPersonal bool

	// TimeZone is the IANA zone name, such as Asia/Kolkata, that the working week is written in.
	TimeZone string

	// CurrencyCode is the ISO 4217 code that a new account or budget uses when it names none.
	CurrencyCode string
}

// presetStatuses are the statuses a new workspace starts with, in board order.
var presetStatuses = []struct {
	name     string
	category string
}{
	{"Backlog", "to_do"},
	{"To do", "to_do"},
	{"In progress", "in_progress"},
	{"In review", "in_progress"},
	{"Done", "done"},
}

// defaultCurrencyCode is the currency a new workspace starts in.
const defaultCurrencyCode = "USD"

// currencyCodePattern matches an ISO 4217 code written in capitals, such as USD.
var currencyCodePattern = regexp.MustCompile(`^[A-Z]{3}$`)

// IsCurrencyCode reports whether a code is three capital letters, such as USD.
func IsCurrencyCode(code string) bool {
	return currencyCodePattern.MatchString(code)
}

// defaultWorkingHours is the working day a new workspace starts with: Monday to Friday from 09:00
// for 8 hours. The weekday numbers are time.Weekday values, where Monday is 1.
const (
	defaultStartTime    = "09:00"
	defaultWorkingHours = 8
)

// ValidateTimeZone checks that a name is a time zone the server knows. An empty name means UTC.
// "Local" is refused, because it means the server's own zone and not a place.
func ValidateTimeZone(name string) (string, error) {
	if name == "" {
		return "UTC", nil
	}

	if name == "Local" {
		return "", fmt.Errorf("%q is not a known time zone", name)
	}

	_, err := time.LoadLocation(name)
	if err != nil {
		return "", fmt.Errorf("%q is not a known time zone", name)
	}

	return name, nil
}

// CreatePersonal gives a user their own workspace, makes them its member, and fills it with the
// preset statuses, categories and account, and the default working week. It runs in the caller's transaction, so a failure
// leaves nothing half made.
func CreatePersonal(ctx context.Context, tx pgx.Tx, userID uuid.UUID, timeZone string) (Workspace, error) {
	workspace := Workspace{Name: "Personal", IsPersonal: true, TimeZone: timeZone, CurrencyCode: defaultCurrencyCode}

	err := tx.QueryRow(ctx,
		`INSERT INTO workspaces (name, is_personal, time_zone, currency_code)
		VALUES ($1, TRUE, $2, $3) RETURNING id`,
		workspace.Name, workspace.TimeZone, workspace.CurrencyCode,
	).Scan(&workspace.ID)
	if err != nil {
		return Workspace{}, fmt.Errorf("insert the personal workspace: %w", err)
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO workspace_members (workspace_id, user_id) VALUES ($1, $2)`,
		workspace.ID, userID,
	)
	if err != nil {
		return Workspace{}, fmt.Errorf("insert the workspace member: %w", err)
	}

	for position, status := range presetStatuses {
		_, err = tx.Exec(ctx,
			`INSERT INTO statuses (workspace_id, name, category, position)
			VALUES ($1, $2, $3::status_category, $4)`,
			workspace.ID, status.name, status.category, position,
		)
		if err != nil {
			return Workspace{}, fmt.Errorf("insert the preset status %q: %w", status.name, err)
		}
	}

	err = createFinancePresets(ctx, tx, workspace.ID, workspace.CurrencyCode)
	if err != nil {
		return Workspace{}, err
	}

	err = createDefaultWorkingWeek(ctx, tx, workspace.ID)
	if err != nil {
		return Workspace{}, err
	}

	return workspace, nil
}

// createDefaultWorkingWeek gives a workspace its default working week, Monday to Friday.
func createDefaultWorkingWeek(ctx context.Context, tx pgx.Tx, workspaceID uuid.UUID) error {
	var weekID uuid.UUID

	err := tx.QueryRow(ctx,
		`INSERT INTO working_weeks (workspace_id) VALUES ($1) RETURNING id`,
		workspaceID,
	).Scan(&weekID)
	if err != nil {
		return fmt.Errorf("insert the working week: %w", err)
	}

	for weekday := time.Monday; weekday <= time.Friday; weekday++ {
		_, err = tx.Exec(ctx,
			`INSERT INTO working_week_days (working_week_id, weekday, start_time, working_hours)
			VALUES ($1, $2, $3::time, $4)`,
			weekID, int(weekday), defaultStartTime, defaultWorkingHours,
		)
		if err != nil {
			return fmt.Errorf("insert the working day %s: %w", weekday, err)
		}
	}

	return nil
}
