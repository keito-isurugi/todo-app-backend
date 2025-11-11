package grpc

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pkgErrors "github.com/isurugikeito/todo-app-backend/pkg/errors"
)

// convertToGRPCError はドメインエラーをgRPCエラーに変換
func convertToGRPCError(err error) error {
	if err == nil {
		return nil
	}

	// AppErrorの場合は、エラーコードに応じてgRPCステータスコードに変換
	var appErr *pkgErrors.AppError
	if errors.As(err, &appErr) {
		grpcCode := appErrToGRPCCode(appErr.Code)
		return status.Error(grpcCode, appErr.Message)
	}

	// その他のエラーはInternalエラーとして返す
	return status.Error(codes.Internal, "Internal server error")
}

// appErrToGRPCCode はAppErrorのエラーコードをgRPCステータスコードに変換
func appErrToGRPCCode(code pkgErrors.ErrorCode) codes.Code {
	switch code {
	case pkgErrors.ErrCodeBadRequest:
		return codes.InvalidArgument
	case pkgErrors.ErrCodeUnauthorized:
		return codes.Unauthenticated
	case pkgErrors.ErrCodeForbidden:
		return codes.PermissionDenied
	case pkgErrors.ErrCodeNotFound:
		return codes.NotFound
	case pkgErrors.ErrCodeConflict:
		return codes.AlreadyExists
	case pkgErrors.ErrCodeValidation:
		return codes.InvalidArgument
	case pkgErrors.ErrCodeUnprocessable:
		return codes.InvalidArgument
	case pkgErrors.ErrCodeInternal:
		return codes.Internal
	case pkgErrors.ErrCodeNotImplemented:
		return codes.Unimplemented
	case pkgErrors.ErrCodeServiceUnavailable:
		return codes.Unavailable
	default:
		return codes.Internal
	}
}

