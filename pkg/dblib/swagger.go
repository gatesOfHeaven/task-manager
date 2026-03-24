package dblib

import "github.com/getkin/kin-openapi/openapi3"

var PostgresToSwaggerTypeMapping = map[string]func() *openapi3.Schema{
	"github.com/jackc/pgx/v5/pgtype.UUID":        func() *openapi3.Schema { return openapi3.NewUUIDSchema() },
	"github.com/jackc/pgx/v5/pgtype.Text":        func() *openapi3.Schema { return openapi3.NewStringSchema() },
	"github.com/jackc/pgx/v5/pgtype.Timestamptz": func() *openapi3.Schema { return openapi3.NewStringSchema().WithFormat("date-time") },
	"github.com/jackc/pgx/v5/pgtype.Int4":        func() *openapi3.Schema { return openapi3.NewIntegerSchema() },
	"github.com/jackc/pgx/v5/pgtype.Int8":        func() *openapi3.Schema { return openapi3.NewIntegerSchema() },
	"github.com/jackc/pgx/v5/pgtype.Bool":        func() *openapi3.Schema { return openapi3.NewBoolSchema() },
	"github.com/jackc/pgx/v5/pgtype.Float8":      func() *openapi3.Schema { return openapi3.NewFloat64Schema() },
	"github.com/jackc/pgx/v5/pgtype.Date":        func() *openapi3.Schema { return openapi3.NewStringSchema().WithFormat("date") },
}