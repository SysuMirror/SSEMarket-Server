// 用于处理 Web 应用程序中的跨源资源共享（CORS）。
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 只反射第一方页面的 Origin。星号配合 Allow-Credentials 会让任意网站跨源读取
// 未登录也能拿到的响应。无 Origin 的原生客户端不受影响。
var allowedCORSOrigins = map[string]struct{}{
	"https://ssemarket.cn":        {},
	"https://www.ssemarket.cn":    {},
	"https://admin.ssemarket.cn":  {},
	"https://mp-app.ssemarket.cn": {},
	"http://localhost:5173":       {},
	"http://127.0.0.1:5173":       {},
	"http://localhost:8080":       {},
	"http://127.0.0.1:8080":       {},
}

func CORSMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		origin := ctx.GetHeader("Origin")
		if _, ok := allowedCORSOrigins[origin]; ok {
			ctx.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			ctx.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			ctx.Writer.Header().Set("Vary", "Origin")
		}
		ctx.Writer.Header().Set("Access-Control-Max-Age", "86400")
		ctx.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		ctx.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if ctx.Request.Method == http.MethodOptions {
			ctx.AbortWithStatus(http.StatusNoContent)
			return
		}
		ctx.Next()
	}
}
