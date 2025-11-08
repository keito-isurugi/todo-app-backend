package logger

import (
	"fmt"
	"os"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger はアプリケーション全体で使用するロガー
var Logger *zap.Logger

// Config はロガーの設定
type Config struct {
	Level    string // debug, info, warn, error
	Encoding string // json, console
	AppEnv   string // development, production
}

// Initialize はロガーを初期化
func Initialize(cfg *Config) error {
	// ログレベルの設定
	level, err := parseLevel(cfg.Level)
	if err != nil {
		return fmt.Errorf("failed to parse log level: %w", err)
	}

	// エンコーディングの設定
	encoding := cfg.Encoding
	if encoding == "" {
		encoding = "json"
	}

	// エンコーダーの設定
	encoderConfig := getEncoderConfig(cfg.AppEnv)

	// Zapの設定
	zapConfig := zap.Config{
		Level:            zap.NewAtomicLevelAt(level),
		Development:      cfg.AppEnv == "development",
		Encoding:         encoding,
		EncoderConfig:    encoderConfig,
		OutputPaths:      []string{"stdout"},
		ErrorOutputPaths: []string{"stderr"},
	}

	// ロガーの構築
	logger, err := zapConfig.Build(
		zap.AddCallerSkip(1), // ラッパー関数を考慮してスタックを1つスキップ
	)
	if err != nil {
		return fmt.Errorf("failed to build logger: %w", err)
	}

	Logger = logger
	return nil
}

// parseLevel は文字列からログレベルをパース
func parseLevel(level string) (zapcore.Level, error) {
	switch strings.ToLower(level) {
	case "debug":
		return zapcore.DebugLevel, nil
	case "info":
		return zapcore.InfoLevel, nil
	case "warn", "warning":
		return zapcore.WarnLevel, nil
	case "error":
		return zapcore.ErrorLevel, nil
	default:
		return zapcore.InfoLevel, fmt.Errorf("unknown log level: %s", level)
	}
}

// getEncoderConfig は環境に応じたエンコーダー設定を返す
func getEncoderConfig(appEnv string) zapcore.EncoderConfig {
	if appEnv == "development" {
		// 開発環境用：読みやすい形式
		return zapcore.EncoderConfig{
			TimeKey:        "time",
			LevelKey:       "level",
			NameKey:        "logger",
			CallerKey:      "caller",
			FunctionKey:    zapcore.OmitKey,
			MessageKey:     "msg",
			StacktraceKey:  "stacktrace",
			LineEnding:     zapcore.DefaultLineEnding,
			EncodeLevel:    zapcore.CapitalColorLevelEncoder, // カラー表示
			EncodeTime:     zapcore.ISO8601TimeEncoder,
			EncodeDuration: zapcore.StringDurationEncoder,
			EncodeCaller:   zapcore.ShortCallerEncoder,
		}
	}

	// 本番環境用：JSON形式
	return zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "message",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
}

// Sync はバッファをフラッシュ（アプリケーション終了時に呼び出す）
func Sync() {
	if Logger != nil {
		_ = Logger.Sync()
	}
}

// ラッパー関数（便利なヘルパー）

// Debug はデバッグレベルのログを出力
func Debug(msg string, fields ...zap.Field) {
	if Logger != nil {
		Logger.Debug(msg, fields...)
	}
}

// Info は情報レベルのログを出力
func Info(msg string, fields ...zap.Field) {
	if Logger != nil {
		Logger.Info(msg, fields...)
	}
}

// Warn は警告レベルのログを出力
func Warn(msg string, fields ...zap.Field) {
	if Logger != nil {
		Logger.Warn(msg, fields...)
	}
}

// Error はエラーレベルのログを出力
func Error(msg string, fields ...zap.Field) {
	if Logger != nil {
		Logger.Error(msg, fields...)
	}
}

// Fatal は致命的エラーのログを出力し、プロセスを終了
func Fatal(msg string, fields ...zap.Field) {
	if Logger != nil {
		Logger.Fatal(msg, fields...)
	} else {
		// Loggerが初期化されていない場合は標準エラー出力
		fmt.Fprintf(os.Stderr, "FATAL: %s\n", msg)
		os.Exit(1)
	}
}

// Panic はパニックレベルのログを出力し、パニックを発生
func Panic(msg string, fields ...zap.Field) {
	if Logger != nil {
		Logger.Panic(msg, fields...)
	} else {
		panic(msg)
	}
}

// With は追加フィールドを持つ新しいロガーを作成
func With(fields ...zap.Field) *zap.Logger {
	if Logger != nil {
		return Logger.With(fields...)
	}
	return zap.NewNop()
}
