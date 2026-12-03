package handler

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"blog/middle"
	"blog/modle"
	"blog/pkg"
	"blog/store"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 头像最大为5MB
const maxAvatarSize = 5 << 20

type UserHandler struct {
	user  *store.UserStore
	blogs *store.BlogStore
	jwt   *pkg.JWTManager
}

func NewUserHandler(user *store.UserStore, blogs *store.BlogStore, jwtManager *pkg.JWTManager) *UserHandler {
	return &UserHandler{user: user, blogs: blogs, jwt: jwtManager}
}

type UserRequest struct {
	UserName string `json:"username" binding:"required,max=32"`
	Password string `json:"password" binding:"required,max=72"`
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req UserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "用户名/密码异常"})
		return
	}

	req.UserName = strings.TrimSpace(req.UserName)
	if req.UserName == "" {
		c.JSON(400, gin.H{"error": "用户名不能为空"})
		return
	}

	exists, err := h.user.IsUserNameExists(req.UserName)
	if err != nil {
		c.JSON(500, gin.H{"error": "服务器错误(1)"})
		return
	}
	if exists {
		c.JSON(409, gin.H{"error": "用户名被占用"})
		return
	}

	passwordHash, err := pkg.HashPassword(req.Password)
	if err != nil {
		c.JSON(400, gin.H{"error": "密码格式不合法"})
		return
	}

	user := &modle.User{UserName: req.UserName, Password: passwordHash}
	if err := h.user.CreateNewUser(user); err != nil {
		c.JSON(500, gin.H{"error": "创建用户失败"})
		return
	}

	c.JSON(201, gin.H{"message": "用户创建成功"})
}

func (h *UserHandler) UpdatePassword(c *gin.Context) {
	var req struct {
		Password string `json:"password" binding:"required,max=72"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "密码异常"})
		return
	}

	userID := middle.GetUserID(c)

	passwordHash, err := pkg.HashPassword(req.Password)
	if err != nil {
		c.JSON(400, gin.H{"error": "密码格式不合法"})
		return
	}

	if err := h.user.UpdatePassword(userID, passwordHash); err != nil {
		c.JSON(500, gin.H{"error": "服务器错误"})
		return
	}

	c.JSON(200, gin.H{"message": "密码已更改"})
}

// 个人空间
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := middle.GetUserID(c)
	profile, err := h.user.GetProfile(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取个人资料失败"})
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := middle.GetUserID(c)
	var req struct {
		Signature string `json:"signature" binding:"max=300"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "个性签名不能超过 300 个字符"})
		return
	}
	if err := h.user.UpdateSignature(userID, strings.TrimSpace(req.Signature)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存个性签名失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"signature": strings.TrimSpace(req.Signature)})
}

func (h *UserHandler) UploadAvatar(c *gin.Context) {
	userID := middle.GetUserID(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAvatarSize+1024) //限制下body的size
	fileHeader, err := c.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未找到上传的头像"})
		return
	}
	if fileHeader.Size > maxAvatarSize {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "图片不能超过 5 MB"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取图片失败"})
		return
	}
	defer file.Close()

	format, err := validateAvatar(file) //下面自定义的方法
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取图片失败"})
		return
	}

	oldURL, err := h.user.GetUrlByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取原头像失败"})
		return
	}

	extension := ".jpg"
	if format == "png" {
		extension = ".png"
	}

	name, err := randomAvatarName()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成图片名称失败"})
		return
	}

	uidname := strconv.FormatUint(uint64(userID), 10) + name
	path := filepath.Join("picture", uidname+extension) //Join函数就用来加/
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建图片目录失败"})
		return
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		os.Remove(path)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存图片失败"})
		return
	}

	avatarURL := "/picture/" + uidname + extension
	if err := h.user.UpdateAvatar(userID, avatarURL); err != nil {
		os.Remove(path)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新头像失败"})
		return
	}

	if oldURL != "" && oldURL != "/picture/default-avatar.svg" {
		_ = os.Remove(filepath.Join("picture", filepath.Base(oldURL)))
	}

	c.JSON(http.StatusOK, gin.H{"avatar_url": avatarURL})
}

func validateAvatar(file io.ReadSeeker) (string, error) {
	config, format, err := image.DecodeConfig(file)
	if err != nil || (format != "jpeg" && format != "png") {
		return "", errors.New("仅支持有效的 JPG 或 PNG 图片")
	}
	if config.Width > 2048 || config.Height > 2048 {
		return "", errors.New("图片尺寸不能超过 2048 × 2048")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil { //将文件读取的位置移回开头
		return "", errors.New("读取图片失败")
	}
	return format, nil
}

func randomAvatarName() (string, error) {
	var randomBytes [16]byte
	if _, err := rand.Read(randomBytes[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(randomBytes[:]), nil
}

func (h *UserHandler) Login(c *gin.Context) {
	var req UserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "用户名/密码异常"})
		return
	}

	user, err := h.user.GetUserByUserName(strings.TrimSpace(req.UserName))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(401, gin.H{"error": "用户名或密码错误"})
			return
		}
		c.JSON(500, gin.H{"error": "服务器错误(2)"})
		return
	}
	if !pkg.ComparePassword(user.Password, req.Password) {
		c.JSON(401, gin.H{"error": "用户名或密码错误"})
		return
	}

	token, err := h.jwt.GiveToken(user.UID)
	if err != nil {
		c.JSON(500, gin.H{"error": "生成登录令牌失败"})
		return
	}

	c.JSON(200, gin.H{"uid": user.UID, "username": user.UserName, "token": token})
}

func (h *UserHandler) GetPublicAuthor(c *gin.Context) {
	parsedID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || parsedID == 0 || uint64(uint(parsedID)) != parsedID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户 ID 无效"})
		return
	}
	uid := uint(parsedID)
	profile, err := h.user.GetProfile(uid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "作者不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取作者资料失败"})
		return
	}
	posts, err := h.blogs.ListPublicByUID(uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取作者文章失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"profile": profile, "posts": posts})
}
