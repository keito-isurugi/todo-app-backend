package logger

import (
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// RequestLogger はHTTPリクエストをロギングするミドルウェア
func RequestLogger() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			// リクエスト情報を記録
			req := c.Request()
			res := c.Response()

			// ハンドラー実行
			err := next(c)

			// レスポンス情報を記録
			fields := []zap.Field{
				zap.String("method", req.Method),
				zap.String("path", req.URL.Path),
				zap.String("query", req.URL.RawQuery),
				zap.Int("status", res.Status),
				zap.Int64("size", res.Size),
				zap.String("ip", c.RealIP()),
				zap.String("user_agent", req.UserAgent()),
				zap.Duration("latency", time.Since(start)),
			}

			// エラーがある場合は追加
			if err != nil {
				fields = append(fields, zap.Error(err))
				Error("HTTP request failed", fields...)
			} else {
				// ステータスコードに応じてログレベルを変更
				if res.Status >= 500 {
					Error("HTTP request completed with server error", fields...)
				} else if res.Status >= 400 {
					Warn("HTTP request completed with client error", fields...)
				} else {
					Info("HTTP request completed", fields...)
				}
			}

			return err
		}
	}
}

// Recovery はパニックをキャッチしてログに記録するミドルウェア
func Recovery() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			defer func() {
				if r := recover(); r != nil {
					err, ok := r.(error)
					if !ok {
						err = echo.NewHTTPError(500, r)
					}

					Error("Panic recovered",
						zap.String("method", c.Request().Method),
						zap.String("path", c.Request().URL.Path),
						zap.Any("panic", r),
						zap.Stack("stacktrace"),
					)

					c.Error(err)
				}
			}()
			return next(c)
		}
	}
}
