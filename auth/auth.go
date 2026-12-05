package auth

import (
	"context"
	"go-mvc-app/config"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const SessionCookieName = "admin_session"

func SetAuthCookie(w http.ResponseWriter, email string) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    email,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(24 * time.Hour),
	})
}

func RequireAdminAuthGin() gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Request.Cookie(SessionCookieName)
		if err != nil || cookie.Value == "" {
			c.Redirect(http.StatusSeeOther, "/admin/login?error=unauthorized")
			c.Abort()
			return
		}
		ctx := context.WithValue(c.Request.Context(), config.AdminEmailKey, cookie.Value)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func ClearAuthCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}
