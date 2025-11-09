package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/isurugikeito/todo-app-backend/pkg/errors"
	"github.com/isurugikeito/todo-app-backend/pkg/logger"
)

// CustomErrorHandler はカスタムエラーハンドラー
func CustomErrorHandler(err error, c echo.Context) {
	// すでにレスポンスが送信されている場合は何もしない
	if c.Response().Committed {
		return
	}

	// HTTPステータスコードを取得
	code := errors.GetStatusCode(err)

	// Echoの HTTPErrorの場合は特別に処理
	if he, ok := err.(*echo.HTTPError); ok {
		code = he.Code
		if he.Internal != nil {
			err = he.Internal
		}
	}

	// エラーレスポンスを作成
	response := errors.GetErrorResponse(err)

	// ログレベルを決定
	logError(code, c, err)

	// レスポンスを送信
	if c.Request().Method == http.MethodHead {
		// HEADリクエストの場合はボディを送らない
		if err := c.NoContent(code); err != nil {
			logger.Error("Failed to send HEAD response", zap.Error(err))
		}
	} else {
		if err := c.JSON(code, response); err != nil {
			logger.Error("Failed to send JSON response", zap.Error(err))
		}
	}
}

// logError はエラーをログ出力
func logError(code int, c echo.Context, err error) {
	fields := []zap.Field{
		zap.Int("status", code),
		zap.String("method", c.Request().Method),
		zap.String("path", c.Request().URL.Path),
		zap.String("ip", c.RealIP()),
		zap.Error(err),
	}

	// リクエストIDがあれば追加
	if reqID := c.Response().Header().Get(echo.HeaderXRequestID); reqID != "" {
		fields = append(fields, zap.String("request_id", reqID))
	}

	// ステータスコードに応じてログレベルを変更
	switch {
	case code >= 500:
		// サーバーエラー
		logger.Error("Server error occurred", fields...)
	case code >= 400:
		// クライアントエラー
		logger.Warn("Client error occurred", fields...)
	default:
		// その他（通常は発生しない）
		logger.Info("Request completed with error", fields...)
	}
}
