package httplib

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/valyala/fasthttp"
	"gopkg.in/yaml.v3"
)

var OpenAPI *openapi3.T

func InitOpenAPI() {
	OpenAPI = &openapi3.T{
		OpenAPI: "3.0.3",
		Info: &openapi3.Info{
			Title:       "Task Manager API",
			Description: "REST API for a project management platform with GitLab integration",
			Version:     "1.0.0",
		},
		Paths: &openapi3.Paths{},
		Components: &openapi3.Components{
			SecuritySchemes: openapi3.SecuritySchemes{
				"BearerAuth": &openapi3.SecuritySchemeRef{
					Value: &openapi3.SecurityScheme{
						Type:         "http",
						Scheme:       "bearer",
						BearerFormat: "JWT",
						Description:  "JWT access token issued by POST /api/v1/auth/login",
					},
				},
			},
		},
		Tags: openapi3.Tags{
			{Name: "Auth", Description: "Authentication — register, login, token refresh, logout"},
			{Name: "Users", Description: "User search"},
			{Name: "Organizations", Description: "Organization management"},
			{Name: "Members", Description: "Organization member management"},
			{Name: "Roles", Description: "Organization role management"},
			{Name: "Projects", Description: "Project management"},
			{Name: "GitLab", Description: "GitLab webhook receivers"},
		},
	}
}

// GenerateSwaggerEndpoint builds and registers an OpenAPI operation.
// secured=true adds the BearerAuth requirement to the operation.
func GenerateSwaggerEndpoint[P, Q, B, H, R any](path, method, summary string, secured bool) {
	op := &openapi3.Operation{
		OperationID: operationID(method, path),
		Summary:     summary,
		Tags:        []string{tagFromPath(path)},
		Parameters:  openapi3.NewParameters(),
		Responses:   openapi3.NewResponses(),
	}

	if secured {
		op.Security = &openapi3.SecurityRequirements{
			openapi3.SecurityRequirement{"BearerAuth": []string{}},
		}
	}

	addParamsFromStruct[P](op, "path")
	addParamsFromStruct[Q](op, "query")
	addParamsFromStruct[H](op, "header")
	addBodyFromStruct[B](op)
	addResponseFromStruct[R](op, method)
	addErrorResponses(op, secured)

	OpenAPI.AddOperation(path, method, op)
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func operationID(method, path string) string {
	return fmt.Sprintf("%s_%s", strings.ToLower(method), strings.ReplaceAll(path, "/", "_"))
}

func tagFromPath(path string) string {
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	// Collect meaningful (non-param, non-version) segments.
	var segs []string
	for _, p := range parts {
		if p == "" || p == "api" || p == "v1" || strings.HasPrefix(p, "{") {
			continue
		}
		segs = append(segs, p)
	}
	if len(segs) == 0 {
		return "General"
	}
	switch {
	case segs[0] == "auth":
		return "Auth"
	case segs[0] == "gitlab":
		return "GitLab"
	case len(segs) >= 2 && segs[1] == "members":
		return "Members"
	case len(segs) >= 2 && segs[1] == "roles":
		return "Roles"
	case len(segs) >= 2 && segs[1] == "projects":
		return "Projects"
	case segs[0] == "organizations":
		return "Organizations"
	default:
		r, size := utf8.DecodeRuneInString(segs[0])
		return string(unicode.ToUpper(r)) + segs[0][size:]
	}
}

func addParamsFromStruct[T any](op *openapi3.Operation, location string) {
	t := reflect.TypeOf((*T)(nil)).Elem()
	if t.Kind() != reflect.Struct || t.NumField() == 0 {
		return
	}
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		name := field.Tag.Get(location)
		if name == "" {
			continue
		}
		param := &openapi3.Parameter{
			Name:     name,
			In:       location,
			Required: strings.Contains(string(field.Tag), "required"),
			Schema:   openapi3.NewSchemaRef("", schemaFromType(field.Type)),
		}
		op.AddParameter(param)
	}
}

func addBodyFromStruct[T any](op *openapi3.Operation) {
	t := reflect.TypeOf((*T)(nil)).Elem()
	if t.Kind() != reflect.Struct || t.NumField() == 0 {
		return
	}
	op.RequestBody = &openapi3.RequestBodyRef{
		Value: &openapi3.RequestBody{
			Required: true,
			Content:  openapi3.NewContentWithJSONSchemaRef(openapi3.NewSchemaRef("", schemaFromStruct(t))),
		},
	}
}

func addResponseFromStruct[R any](op *openapi3.Operation, method string) {
	// Pick the success status code by convention.
	code := "200"
	switch strings.ToUpper(method) {
	case "POST":
		code = "201"
	case "DELETE":
		code = "204"
	}

	t := reflect.TypeOf((*Response[R])(nil)).Elem()
	schema := schemaFromStruct(t)
	op.Responses.Set(code, &openapi3.ResponseRef{
		Value: &openapi3.Response{
			Description: strPtr(statusText(code)),
			Content:     openapi3.NewContentWithJSONSchemaRef(openapi3.NewSchemaRef("", schema)),
		},
	})
}

func addErrorResponses(op *openapi3.Operation, secured bool) {
	errSchema := openapi3.NewObjectSchema().
		WithProperty("message", openapi3.NewObjectSchema().
			WithProperty("code", openapi3.NewStringSchema()).
			WithProperty("text", openapi3.NewStringSchema())).
		WithProperty("data", openapi3.NewObjectSchema())

	set := func(code, desc string) {
		op.Responses.Set(code, &openapi3.ResponseRef{
			Value: &openapi3.Response{
				Description: strPtr(desc),
				Content:     openapi3.NewContentWithJSONSchemaRef(openapi3.NewSchemaRef("", errSchema)),
			},
		})
	}

	if secured {
		set("401", "Unauthorized — missing or invalid token")
		set("403", "Forbidden — insufficient permissions or expired token")
	}
	set("422", "Validation error")
	set("500", "Internal server error")
}

// ── Schema builders ───────────────────────────────────────────────────────────

// pgtypeMapping maps pgtype struct qualified names to OpenAPI schemas.
var pgtypeMapping = map[string]func() *openapi3.Schema{
	"github.com/jackc/pgx/v5/pgtype.UUID":        func() *openapi3.Schema { return openapi3.NewUUIDSchema() },
	"github.com/jackc/pgx/v5/pgtype.Text":        func() *openapi3.Schema { return openapi3.NewStringSchema() },
	"github.com/jackc/pgx/v5/pgtype.Timestamptz": func() *openapi3.Schema { return openapi3.NewStringSchema().WithFormat("date-time") },
	"github.com/jackc/pgx/v5/pgtype.Int4":        func() *openapi3.Schema { return openapi3.NewIntegerSchema() },
	"github.com/jackc/pgx/v5/pgtype.Int8":        func() *openapi3.Schema { return openapi3.NewIntegerSchema() },
	"github.com/jackc/pgx/v5/pgtype.Bool":        func() *openapi3.Schema { return openapi3.NewBoolSchema() },
	"github.com/jackc/pgx/v5/pgtype.Float8":      func() *openapi3.Schema { return openapi3.NewFloat64Schema() },
	"github.com/jackc/pgx/v5/pgtype.Date":        func() *openapi3.Schema { return openapi3.NewStringSchema().WithFormat("date") },
}

func schemaFromType(t reflect.Type) *openapi3.Schema {
	// Dereference pointer.
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	switch t.Kind() {
	case reflect.String:
		return openapi3.NewStringSchema()
	case reflect.Bool:
		return openapi3.NewBoolSchema()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return openapi3.NewIntegerSchema()
	case reflect.Float32, reflect.Float64:
		return openapi3.NewFloat64Schema()
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			return openapi3.NewBytesSchema() // []byte
		}
		return openapi3.NewArraySchema().WithItems(schemaFromType(t.Elem()))
	case reflect.Array:
		return openapi3.NewArraySchema().WithItems(schemaFromType(t.Elem()))
	case reflect.Struct:
		key := t.PkgPath() + "." + t.Name()
		if fn, ok := pgtypeMapping[key]; ok {
			return fn()
		}
		return schemaFromStruct(t)
	default:
		return openapi3.NewStringSchema()
	}
}

func schemaFromStruct(t reflect.Type) *openapi3.Schema {
	s := openapi3.NewObjectSchema()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		jsonTag := f.Tag.Get("json")
		if jsonTag == "-" {
			continue
		}
		name := strings.Split(jsonTag, ",")[0]
		if name == "" {
			name = strings.ToLower(f.Name)
		}
		s.Properties[name] = openapi3.NewSchemaRef("", schemaFromType(f.Type))
	}
	return s
}

func statusText(code string) string {
	switch code {
	case "200":
		return "OK"
	case "201":
		return "Created"
	case "204":
		return "No Content"
	default:
		return code
	}
}

func strPtr(s string) *string { return &s }

// ── HTTP Handlers ─────────────────────────────────────────────────────────────

func SwaggerJSONHandler(ctx *fasthttp.RequestCtx) {
	data, err := json.MarshalIndent(OpenAPI, "", "  ")
	if err != nil {
		ctx.SetStatusCode(500)
		ctx.SetBodyString(err.Error())
		return
	}
	ctx.Response.Header.Set(fasthttp.HeaderContentType, "application/json")
	ctx.SetBody(data)
}

func SwaggerYAMLHandler(ctx *fasthttp.RequestCtx) {
	data, err := yaml.Marshal(OpenAPI)
	if err != nil {
		ctx.SetStatusCode(500)
		ctx.SetBodyString(err.Error())
		return
	}
	ctx.Response.Header.Set(fasthttp.HeaderContentType, "application/x-yaml")
	ctx.SetBody(data)
}

func SwaggerUIHandler(ctx *fasthttp.RequestCtx) {
	html := `<!DOCTYPE html>
<html>
  <head>
    <title>Task Manager API</title>
    <meta charset="utf-8"/>
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"/>
    <style>body{margin:0}</style>
  </head>
  <body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script>
      SwaggerUIBundle({
        url: '/openapi.json',
        dom_id: '#swagger-ui',
        presets: [SwaggerUIBundle.presets.apis, SwaggerUIBundle.SwaggerUIStandalonePreset],
        layout: 'BaseLayout',
        deepLinking: true,
        persistAuthorization: true,
      });
    </script>
  </body>
</html>`
	ctx.Response.Header.Set("Content-Type", "text/html; charset=utf-8")
	ctx.SetBodyString(html)
}
