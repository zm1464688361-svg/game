// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package middleware

import (
	"net/http"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	"tuyou-support/internal/config"
)

// AuthMiddleware 校验游戏侧登录态票据（BR-08 权限与敏感信息）。
// 客服系统不持有密码，只校验游戏侧签发的 JWT；校验通过后把玩家身份注入请求头，
// 供后续 logic 使用。数据范围校验（坐席只能看自己的工单）在各 logic 内执行。
type AuthMiddleware struct {
	secret string
}

func NewAuthMiddleware(c config.Config) *AuthMiddleware {
	return &AuthMiddleware{secret: c.JwtAuth.AccessSecret}
}

func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r)
		if token == "" {
			http.Error(w, `{"code":401,"msg":"missing token"}`, http.StatusUnauthorized)
			return
		}
		// TODO: 接入游戏侧公钥校验（jwt-go / go-zero jwt 中间件二选一）。
		// 校验通过后写入身份头，示例：
		// r.Header.Set("X-Player-Id", claims.PlayerId)
		// r.Header.Set("X-User-Role", claims.Role) // player | agent | supervisor | approver | qa
		logx.WithContext(r.Context()).Debugf("auth token len=%d", len(token))
		next(w, r)
	}
}

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	return r.Header.Get("X-Auth-Token")
}
