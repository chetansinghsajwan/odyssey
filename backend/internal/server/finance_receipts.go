package server

import (
	"context"
	"fmt"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
)

// receiptTypeError is the message for an upload whose body the generated code did not pass on,
// because its content-type header is not application/octet-stream.
const receiptTypeError = "The receipt must be sent as a PDF, JPEG or PNG file, in the body of the request."

// GetReceipt returns the receipt file of a transaction, with the content type it was stored with.
func (s Server) GetReceipt(ctx context.Context, request api.GetReceiptRequestObject) (api.GetReceiptResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	file, err := s.Finance.GetReceipt(ctx, request.WorkspaceId, request.TransactionId)
	if err != nil {
		return nil, err
	}

	switch file.ContentType {
	case "application/pdf":
		return api.GetReceipt200ApplicationpdfResponse{Body: file.Content, ContentLength: file.SizeBytes}, nil
	case "image/jpeg":
		return api.GetReceipt200ImagejpegResponse{Body: file.Content, ContentLength: file.SizeBytes}, nil
	case "image/png":
		return api.GetReceipt200ImagepngResponse{Body: file.Content, ContentLength: file.SizeBytes}, nil
	}

	_ = file.Content.Close()

	// The database only accepts the three types above, so this is a mistake in the code.
	return nil, fmt.Errorf("a stored receipt has the content type %q", file.ContentType)
}

// PutReceipt attaches a receipt to a transaction, replacing the one it has.
func (s Server) PutReceipt(ctx context.Context, request api.PutReceiptRequestObject) (api.PutReceiptResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, &finance.Error{Kind: finance.KindInvalid, Message: receiptTypeError}
	}

	transaction, err := s.Finance.PutReceipt(ctx, request.WorkspaceId, request.TransactionId, request.Params.FileName, request.Body)
	if err != nil {
		return nil, err
	}

	return api.PutReceipt200JSONResponse(toAPITransaction(transaction)), nil
}

// DeleteReceipt removes the receipt of a transaction.
func (s Server) DeleteReceipt(ctx context.Context, request api.DeleteReceiptRequestObject) (api.DeleteReceiptResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	err = s.Finance.DeleteReceipt(ctx, request.WorkspaceId, request.TransactionId)
	if err != nil {
		return nil, err
	}

	return api.DeleteReceipt204Response{}, nil
}
