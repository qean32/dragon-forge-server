package service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"dragonforge/pkg/repository"
	"dragonforge/pkg/storage"
)

func TestRPCError(t *testing.T) {
	for _, tc := range []struct {
		cause error
		code  codes.Code
	}{
		{repository.ErrReqNil, codes.InvalidArgument},
		{repository.ErrDialogueConflict, codes.Aborted},
		{repository.ErrScenarioConflict, codes.Aborted},
		{storage.ErrMarkdownMissing, codes.FailedPrecondition},
		{storage.ErrMarkdownRead, codes.DataLoss},
		{storage.ErrMarkdownWrite, codes.Unavailable},
		{storage.ErrMarkdownInvalid, codes.InvalidArgument},
		{repository.ErrRequired, codes.InvalidArgument},
		{repository.ErrSelfRelated, codes.InvalidArgument},
		{repository.ErrTagsNotFound, codes.NotFound},
		{repository.ErrRelatedNotFound, codes.NotFound},
		{repository.ErrNotFound, codes.NotFound},
		{repository.ErrAlreadyExists, codes.AlreadyExists},
		{repository.ErrForbidden, codes.PermissionDenied},
		{repository.ErrUnauthorized, codes.Unauthenticated},
		{repository.ErrRefreshTokenAlreadyRevoked, codes.Unauthenticated},
		{repository.ErrCategoryHasChildren, codes.FailedPrecondition},
		{repository.ErrSubCategoryInUse, codes.FailedPrecondition},
		{repository.ErrFileStorageNotConfigured, codes.FailedPrecondition},
		{context.Canceled, codes.Canceled},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
	} {
		if got := status.Code(rpcError(fmt.Errorf("wrapped: %w", tc.cause))); got != tc.code {
			t.Errorf("%v: got %v, want %v", tc.cause, got, tc.code)
		}
	}
	original := status.Error(codes.Aborted, "aborted")
	if rpcError(nil) != nil || rpcError(original) != original {
		t.Fatal("nil and existing statuses should pass through")
	}
	if got := status.Convert(rpcError(errors.New("storage details"))); got.Code() != codes.Internal || got.Message() != "internal error" {
		t.Fatal(got)
	}
	if got := status.Convert(mapUserError(repository.ErrAlreadyExists)); got.Message() != "email already taken" {
		t.Fatal(got)
	}
	if status.Code(rpcError(repository.ErrComplitedPatternsNotFound)) != codes.NotFound {
		t.Fatal("missing pattern")
	}
}
