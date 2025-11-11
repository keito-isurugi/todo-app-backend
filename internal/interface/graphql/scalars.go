package graphql

import (
	"context"
	"fmt"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/ast"
)

// unmarshalInputTime はGraphQLのTimeスカラーをtime.Timeに変換（生成されたコードから呼び出される）
func (ec *executionContext) unmarshalInputTime(ctx context.Context, v interface{}) (time.Time, error) {
	switch value := v.(type) {
	case string:
		return time.Parse(time.RFC3339, value)
	case time.Time:
		return value, nil
	default:
		return time.Time{}, fmt.Errorf("invalid time value: %v", v)
	}
}

// _Time はtime.TimeをGraphQLのTimeスカラーに変換（生成されたコードから呼び出される）
func (ec *executionContext) _Time(ctx context.Context, sel ast.SelectionSet, v *time.Time) graphql.Marshaler {
	if v == nil {
		return graphql.Null
	}
	return graphql.MarshalString(v.Format(time.RFC3339))
}

