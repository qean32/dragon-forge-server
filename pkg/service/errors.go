package service

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"dragonforge/pkg/repository"
	"dragonforge/pkg/storage"
)

func rpcError(err error) error {
	if err == nil {
		return nil
	}
	if st, ok := status.FromError(err); ok && st.Code() != codes.Unknown {
		return err
	}

	switch {
	case errors.Is(err, repository.ErrScenarioConflict):
		return status.Error(codes.Aborted, "scenario revision changed")
	case errors.Is(err, storage.ErrMarkdownMissing):
		return status.Error(codes.FailedPrecondition, "chapter file missing")
	case errors.Is(err, storage.ErrMarkdownRead):
		return status.Error(codes.DataLoss, "cannot read chapter file")
	case errors.Is(err, storage.ErrMarkdownWrite):
		return status.Error(codes.Unavailable, "cannot write chapter file")
	case errors.Is(err, storage.ErrMarkdownInvalid):
		return status.Error(codes.InvalidArgument, "invalid or oversized Markdown")
	case errors.Is(err, repository.ErrDialogueConflict):
		return status.Error(codes.Aborted, err.Error())
	case errors.Is(err, repository.ErrReqNil),
		errors.Is(err, repository.ErrRequired),
		errors.Is(err, repository.ErrInvalid),
		errors.Is(err, repository.ErrSelfRelated):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, repository.ErrNotFound),
		errors.Is(err, repository.ErrTagsNotFound),
		errors.Is(err, repository.ErrRelatedNotFound),
		errors.Is(err, repository.ErrComplitedPatternsNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, repository.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())

	case errors.Is(err, repository.ErrUnauthorized):
		return status.Error(codes.Unauthenticated, err.Error())

	case errors.Is(err, repository.ErrForbidden):
		return status.Error(codes.PermissionDenied, err.Error())

	case errors.Is(err, repository.ErrRefreshTokenAlreadyRevoked):
		return status.Error(codes.Unauthenticated, "refresh token already revoked")
	case errors.Is(err, repository.ErrCategoryHasChildren):
		return status.Error(codes.FailedPrecondition, "category has subcategories")
	case errors.Is(err, repository.ErrSubCategoryInUse):
		return status.Error(codes.FailedPrecondition, "subcategory is in use")
	case errors.Is(err, repository.ErrFileStorageNotConfigured):
		return status.Error(codes.FailedPrecondition, err.Error())

	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")

	default:
		return status.Error(codes.Internal, "internal error")
	}
}
