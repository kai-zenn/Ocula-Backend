package middleware

import (
	"slices"

	"github.com/gin-gonic/gin"
)

// SkipRoutes menjalankan mw untuk semua rute, kecuali rute dengan route pattern (c.FullPath) yang ada di fullPaths.
// Dipakai agar rute transfer file punya batas dan timeout sendiri, tanpa mengubah middleware global.
func SkipRoutes(fullPaths []string, mw gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if slices.Contains(fullPaths, c.FullPath()) {
			c.Next()
			return
		}
		mw(c)
	}
}
