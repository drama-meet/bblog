package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"blog/middle"
	"blog/modle"
	"blog/store"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BlogHandler struct {
	blogs *store.BlogStore
}

func NewBlogHandler(blogs *store.BlogStore) *BlogHandler {
	return &BlogHandler{blogs: blogs}
}

type blogRequest struct {
	Title      string `json:"title" binding:"required,max=200"`
	Excerpt    string `json:"excerpt" binding:"omitempty,max=500"`
	Content    string `json:"content" binding:"required"`
	Status     string `json:"status" binding:"required,oneof=draft published"`
	Visibility string `json:"visibility" binding:"required,oneof=public private"`
}

func (h *BlogHandler) ListMine(c *gin.Context) {
	uid := middle.GetUserID(c)
	posts, err := h.blogs.ListByUID(uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取文章失败"})
		return
	}
	c.JSON(http.StatusOK, posts)
}

func (h *BlogHandler) ListPublic(c *gin.Context) {
	sortBy := c.DefaultQuery("sort", "latest")
	posts, err := h.blogs.ListPublic(sortBy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取广场文章失败"})
		return
	}
	c.JSON(http.StatusOK, posts)
}

func (h *BlogHandler) ListLiked(c *gin.Context) {
	uid := middle.GetUserID(c)
	ids, err := h.blogs.ListLikedIDs(uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取点赞状态失败"})
		return
	}
	c.JSON(http.StatusOK, ids)
}

func (h *BlogHandler) ListComments(c *gin.Context) {
	postID, valid := parseID(c, "id", "文章 ID 无效")
	if !valid {
		return
	}
	comments, err := h.blogs.ListComments(postID)
	if writeStoreError(c, err, "公开文章不存在", "获取评论失败") {
		return
	}
	c.JSON(http.StatusOK, comments)
}

func (h *BlogHandler) CreateComment(c *gin.Context) {
	postID, valid := parseID(c, "id", "文章 ID 无效")
	if !valid {
		return
	}
	var req struct {
		Content string `json:"content" binding:"required,max=2000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Content) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "评论不能为空且不能超过 2000 字"})
		return
	}
	comment, err := h.blogs.CreateComment(middle.GetUserID(c), postID, strings.TrimSpace(req.Content))
	if writeStoreError(c, err, "公开文章不存在", "发表评论失败") {
		return
	}
	c.JSON(http.StatusCreated, comment)
}

func (h *BlogHandler) DeleteComment(c *gin.Context) {
	commentID, valid := parseID(c, "commentID", "评论 ID 无效")
	if !valid {
		return
	}
	if writeStoreError(c, h.blogs.DeleteComment(middle.GetUserID(c), commentID), "评论不存在", "删除评论失败") {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *BlogHandler) Create(c *gin.Context) {
	uid := middle.GetUserID(c)
	post, valid := bindBlogRequest(c)
	if !valid {
		return
	}
	if err := h.blogs.Create(uid, post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建文章失败"})
		return
	}
	c.JSON(http.StatusCreated, post)
}

func (h *BlogHandler) Update(c *gin.Context) {
	uid := middle.GetUserID(c)
	postID, valid := parseID(c, "id", "文章 ID 无效")
	if !valid {
		return
	}
	post, valid := bindBlogRequest(c)
	if !valid {
		return
	}
	if writeStoreError(c, h.blogs.Update(uid, postID, post), "文章不存在", "更新文章失败") {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "文章已更新"})
}

func (h *BlogHandler) Delete(c *gin.Context) {
	uid := middle.GetUserID(c)
	postID, valid := parseID(c, "id", "文章 ID 无效")
	if !valid {
		return
	}
	if writeStoreError(c, h.blogs.Delete(uid, postID), "文章不存在", "删除文章失败") {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *BlogHandler) Like(c *gin.Context) {
	h.setLike(c, true)
}

func (h *BlogHandler) Unlike(c *gin.Context) {
	h.setLike(c, false)
}

func (h *BlogHandler) setLike(c *gin.Context, liked bool) {
	uid := middle.GetUserID(c)
	postID, valid := parseID(c, "id", "文章 ID 无效")
	if !valid {
		return
	}
	var result store.LikeResult
	var err error
	errorMessage := "取消点赞失败"
	if liked {
		errorMessage = "点赞失败"
		result, err = h.blogs.Like(uid, postID)
	} else {
		result, err = h.blogs.Unlike(uid, postID)
	}
	if writeStoreError(c, err, "公开文章不存在", errorMessage) {
		return
	}
	c.JSON(http.StatusOK, result)
}

// 检验文章内容
func bindBlogRequest(c *gin.Context) (*modle.BlogPost, bool) {
	var req blogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文章内容格式错误"})
		return nil, false
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Excerpt = strings.TrimSpace(req.Excerpt)
	req.Content = strings.TrimSpace(req.Content)
	if req.Title == "" || req.Content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "标题和正文不能为空"})
		return nil, false
	}
	return &modle.BlogPost{
		Title: req.Title, Excerpt: req.Excerpt, Content: req.Content,
		Status: req.Status, Visibility: req.Visibility,
	}, true
}

// 检查id是否是合法函数
func parseID(c *gin.Context, param, message string) (uint, bool) {
	value, err := strconv.ParseUint(c.Param(param), 10, 64)
	if err != nil || value == 0 || uint64(uint(value)) != value {
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return 0, false
	}
	return uint(value), true
}

// 数据库报错转为http报错
func writeStoreError(c *gin.Context, err error, notFound, internal string) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": notFound})
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{"error": internal})
	}
	return true
}
