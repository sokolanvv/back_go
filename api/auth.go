package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/labstack/echo/v4"
	echomiddleware "github.com/oapi-codegen/echo-middleware"
	"github.com/sokolanvv/backend/db"
)

type contextKey string

const userIDKey contextKey = "user_id"

func UserIDFromContext(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(userIDKey).(int)
	return id, ok
}

func NewValidatorMiddleware(store *db.Store) (echo.MiddlewareFunc, error) {
	swagger, err := GetSwagger()
	if err != nil {
		return nil, err
	}

	swagger.Servers = nil

	return echomiddleware.OapiRequestValidatorWithOptions(swagger, &echomiddleware.Options{
		Options: openapi3filter.Options{
			AuthenticationFunc: func(ctx context.Context, input *openapi3filter.AuthenticationInput) error {
				if input.SecuritySchemeName != "CookieAuth" {
					return nil
				}

				cookie, err := input.RequestValidationInput.Request.Cookie("session_id")
				if err != nil || cookie.Value == "" {
					return errors.New("No session cookie")
				}

				userID, err := store.ValidateSession(ctx, cookie.Value)

				eCtx := echomiddleware.GetEchoContext(ctx)
				reqCtx := context.WithValue(eCtx.Request().Context(), userIDKey, userID)
				eCtx.SetRequest(eCtx.Request().WithContext(reqCtx))

				return nil
			},
		},
		ErrorHandler: func(c echo.Context, err *echo.HTTPError) error {
			var secErr *openapi3filter.SecurityRequirementsError
			if errors.As(err.Internal, &secErr) {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "unauthorized",
				})
			}

			return c.JSON(err.Code, map[string]interface{}{
				"error": err.Message,
			})
		},
	}), nil
}
