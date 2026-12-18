package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/linuxsuren/open-pxe/internal/auth"
	"github.com/linuxsuren/open-pxe/internal/model"
)

const sessionTTL = 12 * time.Hour

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Server) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "请输入账号和密码")
		return
	}
	key := c.ClientIP()
	if !s.limiter.Allowed(key) {
		fail(c, http.StatusTooManyRequests, "too_many_attempts", "登录尝试过于频繁，请稍后再试")
		return
	}
	user, err := s.store.UserByUsername(strings.TrimSpace(req.Username))
	if err != nil || !auth.CheckPassword(user.PasswordHash, req.Password) {
		s.limiter.Fail(key)
		fail(c, http.StatusUnauthorized, "invalid_credentials", "账号或密码不正确")
		return
	}
	s.limiter.Reset(key)
	if err := s.issueSession(c, user); err != nil {
		s.logger.Error("创建会话失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "登录失败，请稍后重试")
		return
	}
	c.JSON(http.StatusOK, userInfo(user))
}

func (s *Server) issueSession(c *gin.Context, user model.User) error {
	token, err := auth.NewSessionToken()
	if err != nil {
		return err
	}
	if err := s.store.CreateSession(auth.HashToken(token), user.ID, time.Now().Add(sessionTTL)); err != nil {
		return err
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookie, token, int(sessionTTL.Seconds()), "/", "", false, true)
	return nil
}

func (s *Server) me(c *gin.Context) {
	user, _ := c.Get("user")
	c.JSON(http.StatusOK, userInfo(user.(model.User)))
}

func (s *Server) logout(c *gin.Context) {
	if token, ok := c.Get("session_token"); ok {
		_ = s.store.DeleteSession(auth.HashToken(token.(string)))
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookie, "", -1, "/", "", false, true)
	c.Status(http.StatusNoContent)
}

type changePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func (s *Server) changePassword(c *gin.Context) {
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "请填写原密码和新密码")
		return
	}
	if len(req.NewPassword) < 10 {
		fail(c, http.StatusBadRequest, "weak_password", "新密码至少需要 10 个字符")
		return
	}
	if req.NewPassword == req.OldPassword {
		fail(c, http.StatusBadRequest, "same_password", "新密码不能与原密码相同")
		return
	}
	user := c.MustGet("user").(model.User)
	if !auth.CheckPassword(user.PasswordHash, req.OldPassword) {
		fail(c, http.StatusBadRequest, "invalid_old_password", "原密码不正确")
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		s.logger.Error("生成密码哈希失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "服务内部错误，请稍后重试")
		return
	}
	if err := s.store.UpdateUserPassword(user.ID, hash); err != nil {
		s.logger.Error("更新密码失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "服务内部错误，请稍后重试")
		return
	}
	_ = s.store.DeleteUserSessions(user.ID)
	if err := auth.RemovePasswordFile(s.cfg.DataDir); err != nil {
		s.logger.Warn("删除初始密码文件失败", "error", err)
	}
	updated, err := s.store.UserByID(user.ID)
	if err == nil {
		if err := s.issueSession(c, updated); err != nil {
			s.logger.Warn("重新创建会话失败", "error", err)
		}
		user = updated
	}
	c.JSON(http.StatusOK, userInfo(user))
}

func userInfo(u model.User) gin.H {
	return gin.H{"username": u.Username, "must_change_password": u.MustChangePassword}
}

func (s *Server) currentUser(c *gin.Context) model.User {
	return c.MustGet("user").(model.User)
}
