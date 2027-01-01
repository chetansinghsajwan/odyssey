package server

import (
	"context"
	"errors"
	"fmt"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/avatars"
)

// avatarTypeError is the message for an upload whose body the generated code did not pass on,
// because its content-type header is not application/octet-stream.
const avatarTypeError = "The picture must be sent as a JPEG or PNG file, in the body of the request."

// GetMyAvatar returns the signed-in user's profile picture.
func (s Server) GetMyAvatar(ctx context.Context, _ api.GetMyAvatarRequestObject) (api.GetMyAvatarResponseObject, error) {
	user, ok := currentUser(ctx)
	if !ok {
		return nil, errors.New("get-my-avatar ran without a user in the context")
	}

	picture, err := s.Avatars.Get(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	switch picture.ContentType {
	case "image/jpeg":
		return api.GetMyAvatar200ImagejpegResponse{Body: picture.Content, ContentLength: picture.SizeBytes}, nil
	case "image/png":
		return api.GetMyAvatar200ImagepngResponse{Body: picture.Content, ContentLength: picture.SizeBytes}, nil
	}

	_ = picture.Content.Close()

	// The database only accepts the two types above, so this is a mistake in the code.
	return nil, fmt.Errorf("a stored picture has the content type %q", picture.ContentType)
}

// PutMyAvatar sets the signed-in user's profile picture.
func (s Server) PutMyAvatar(ctx context.Context, request api.PutMyAvatarRequestObject) (api.PutMyAvatarResponseObject, error) {
	user, ok := currentUser(ctx)
	if !ok {
		return nil, errors.New("put-my-avatar ran without a user in the context")
	}

	if request.Body == nil {
		return nil, &avatars.Error{Kind: avatars.KindInvalid, Message: avatarTypeError}
	}

	err := s.Avatars.Put(ctx, user.ID, request.Body)
	if err != nil {
		return nil, err
	}

	return api.PutMyAvatar204Response{}, nil
}

// DeleteMyAvatar removes the signed-in user's profile picture.
func (s Server) DeleteMyAvatar(ctx context.Context, _ api.DeleteMyAvatarRequestObject) (api.DeleteMyAvatarResponseObject, error) {
	user, ok := currentUser(ctx)
	if !ok {
		return nil, errors.New("delete-my-avatar ran without a user in the context")
	}

	err := s.Avatars.Delete(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return api.DeleteMyAvatar204Response{}, nil
}
