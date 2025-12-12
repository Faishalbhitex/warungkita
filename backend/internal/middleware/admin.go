package middleware

import (
	"net/http"
	"warungkita/internal/models"
	"warungkita/internal/utils"

	"github.com/gin-gonic/gin"
)

//@middleware:admin-begin
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := c.GetString("user_role")
		
		if userRole != string(models.RoleAdmin) {
			utils.ErrorResponse(c, http.StatusForbidden, "Admin access required")
			c.Abort()
			return
		}

		c.Next()
	}
}
//@middleware:admin-end
