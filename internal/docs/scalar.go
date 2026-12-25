package docs

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/labstack/echo/v5"

	"github.com/ynvara/veltris-service/modules/developer"
	"github.com/ynvara/veltris-service/modules/entity"
	"github.com/ynvara/veltris-service/modules/health"
	"github.com/ynvara/veltris-service/modules/iam/permission"
	"github.com/ynvara/veltris-service/modules/iam/role"
	"github.com/ynvara/veltris-service/modules/iam/role_permission"
	"github.com/ynvara/veltris-service/modules/iam/user"
	"github.com/ynvara/veltris-service/modules/iam/user_permission_additional"
	"github.com/ynvara/veltris-service/modules/iam/user_role"
)

const scalarHTML = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Veltris Service API Documentation</title>
  </head>
  <body>
    <script id="api-reference" data-url="/docs/openapi.json"></script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
  </body>
</html>
`

type openAPIDocument struct {
	OpenAPI    string                 `json:"openapi"`
	Info       openAPIInfo            `json:"info"`
	Tags       []any                  `json:"tags,omitempty"`
	Paths      map[string]any         `json:"paths"`
	Components openAPIComponents      `json:"components"`
}

type openAPIInfo struct {
	Title       string `json:"title"`
	Version     string `json:"version"`
	Description string `json:"description"`
}

type openAPIComponents struct {
	SecuritySchemes map[string]any `json:"securitySchemes,omitempty"`
	Schemas         map[string]any `json:"schemas,omitempty"`
}

type moduleSpecFragment struct {
	Tags       []any `json:"tags"`
	Paths      map[string]any `json:"paths"`
	Components struct {
		Schemas map[string]any `json:"schemas"`
	} `json:"components"`
}

var (
	mergedOnce sync.Once
	mergedSpec []byte
	mergedErr  error
)

func moduleSpecs() [][]byte {
	return [][]byte{
		health.OpenAPISpec(),
		developer.OpenAPISpec(),
		entity.OpenAPISpec(),
		permission.OpenAPISpec(),
		role.OpenAPISpec(),
		rolepermission.OpenAPISpec(),
		user.OpenAPISpec(),
		userrole.OpenAPISpec(),
		userpermissionadditional.OpenAPISpec(),
	}
}

func buildMergedSpec() ([]byte, error) {
	mergedOnce.Do(func() {
		doc := openAPIDocument{
			OpenAPI: "3.0.3",
			Info: openAPIInfo{
				Title:       "Veltris Service API",
				Version:     "1.0.0",
				Description: "API documentation for Veltris Service.",
			},
			Paths: make(map[string]any),
			Components: openAPIComponents{
				SecuritySchemes: map[string]any{
					"EntityKeyAuth": map[string]any{
						"type": "apiKey",
						"in":   "header",
						"name": "X-Entity-Key",
					},
					"BearerAuth": map[string]any{
						"type":         "http",
						"scheme":       "bearer",
						"bearerFormat": "JWT",
					},
				},
				Schemas: map[string]any{
					"ResponseBody": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"code":    map[string]any{"type": "integer", "example": 200},
							"message": map[string]any{"type": "string", "example": "success"},
							"data":    map[string]any{},
							"detail":  map[string]any{},
						},
					},
				},
			},
		}

		for _, raw := range moduleSpecs() {
			var fragment moduleSpecFragment
			if err := json.Unmarshal(raw, &fragment); err != nil {
				mergedErr = err
				return
			}

			doc.Tags = append(doc.Tags, fragment.Tags...)
			for path, item := range fragment.Paths {
				doc.Paths[path] = item
			}
			for name, schema := range fragment.Components.Schemas {
				doc.Components.Schemas[name] = schema
			}
		}

		mergedSpec, mergedErr = json.MarshalIndent(doc, "", "  ")
	})

	return mergedSpec, mergedErr
}

// RegisterRoutes mounts the merged OpenAPI 3.1 spec and Scalar UI endpoints onto the Echo instance.
func RegisterRoutes(e *echo.Echo) {
	e.GET("/docs", func(c *echo.Context) error {
		return c.HTML(http.StatusOK, scalarHTML)
	})

	e.GET("/docs/openapi.json", func(c *echo.Context) error {
		spec, err := buildMergedSpec()
		if err != nil {
			return c.String(http.StatusInternalServerError, "failed to build openapi spec")
		}
		return c.Blob(http.StatusOK, "application/json; charset=utf-8", spec)
	})
}
