package store

import (
	"blog/modle"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BlogStore struct {
	db *gorm.DB
}

func NewBlogStore(db *gorm.DB) *BlogStore {
	return &BlogStore{db: db}
}

func (s *BlogStore) ListByUID(uid uint) ([]modle.BlogPost, error) {
	posts := make([]modle.BlogPost, 0)
	err := s.db.Where("uid = ?", uid).Order("updated_at DESC").Find(&posts).Error
	return posts, err
}

type PlazaPost struct {
	ID        uint      `json:"id"`
	AuthorUID uint      `json:"author_uid"`
	Title     string    `json:"title"`
	Excerpt   string    `json:"excerpt"`
	Content   string    `json:"content"`
	LikeCount uint64    `json:"like_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Author    string    `json:"author"`
	AvatarURL string    `json:"avatar_url"`
	IsLiked   bool      `json:"is_liked"`
}

func (s *BlogStore) ListPublic(sortBy string) ([]PlazaPost, error) {
	return s.listPublic(sortBy, 0)
}

func (s *BlogStore) ListPublicByUID(uid uint) ([]PlazaPost, error) {
	return s.listPublic("latest", uid)
}

func (s *BlogStore) listPublic(sortBy string, uid uint) ([]PlazaPost, error) {
	posts := make([]PlazaPost, 0)
	query := s.db.Table("blog_posts AS p").
		Select("p.id, p.uid AS author_uid, p.title, p.excerpt, p.content, p.like_count, p.created_at, p.updated_at, u.user_name AS author, u.avatar_url").
		Joins("JOIN users AS u ON u.uid = p.uid").
		Where("p.status = ? AND p.visibility = ?", "published", "public")
	if uid != 0 {
		query = query.Where("p.uid = ?", uid)
	}
	if sortBy == "likes" {
		query = query.Order("p.like_count DESC").Order("p.created_at DESC")
	} else {
		query = query.Order("p.created_at DESC")
	}
	if err := query.Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

func (s *BlogStore) ListLikedIDs(uid uint) ([]uint, error) {
	ids := make([]uint, 0)
	err := s.db.Model(&modle.BlogLike{}).
		Where("user_uid = ?", uid).
		Pluck("blog_post_id", &ids).Error
	return ids, err
}

type BlogComment struct {
	ID        uint      `json:"id"`
	UserUID   uint      `json:"user_uid"`
	Author    string    `json:"author"`
	AvatarURL string    `json:"avatar_url"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *BlogStore) ListComments(postID uint) ([]BlogComment, error) {
	if err := s.requirePublicPost(s.db, postID); err != nil {
		return nil, err
	}
	comments := make([]BlogComment, 0)
	err := s.commentQuery().
		Where("c.blog_post_id = ?", postID).
		Order("c.created_at ASC").
		Find(&comments).Error
	return comments, err
}

func (s *BlogStore) CreateComment(uid, postID uint, content string) (*BlogComment, error) {
	if err := s.requirePublicPost(s.db, postID); err != nil {
		return nil, err
	}

	comment := modle.BlogComment{BlogPostID: postID, UserUID: uid, Content: content}
	if err := s.db.Create(&comment).Error; err != nil {
		return nil, err
	}
	var result BlogComment
	err := s.commentQuery().Where("c.id = ?", comment.ID).Take(&result).Error
	return &result, err
}

func (s *BlogStore) commentQuery() *gorm.DB {
	return s.db.Table("blog_comments AS c").
		Select("c.id, c.user_uid, u.user_name AS author, u.avatar_url, c.content, c.created_at").
		Joins("JOIN users AS u ON u.uid = c.user_uid")
}

func (s *BlogStore) requirePublicPost(db *gorm.DB, postID uint) error {
	var post modle.BlogPost
	return db.Select("id").
		Where("id = ? AND status = ? AND visibility = ?", postID, "published", "public").
		Take(&post).Error
}

func (s *BlogStore) DeleteComment(uid, commentID uint) error {
	result := s.db.Where("id = ? AND user_uid = ?", commentID, uid).
		Delete(&modle.BlogComment{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (s *BlogStore) Create(uid uint, post *modle.BlogPost) error {
	post.UID = uid
	return s.db.Create(post).Error
}

func (s *BlogStore) Update(uid, postID uint, post *modle.BlogPost) error {
	result := s.db.Model(&modle.BlogPost{}).
		Where("uid = ? AND id = ?", uid, postID).
		Updates(map[string]interface{}{
			"title":      post.Title,
			"excerpt":    post.Excerpt,
			"content":    post.Content,
			"status":     post.Status,
			"visibility": post.Visibility,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		var existing modle.BlogPost
		if err := s.db.Select("id").
			Where("uid = ? AND id = ?", uid, postID).
			Take(&existing).Error; err != nil {
			return err
		}
	}
	return nil
}

type LikeResult struct {
	LikeCount uint64 `json:"like_count"`
	IsLiked   bool   `json:"is_liked"`
}

func (s *BlogStore) Like(uid, postID uint) (LikeResult, error) {
	return s.setLike(uid, postID, true)
}

func (s *BlogStore) Unlike(uid, postID uint) (LikeResult, error) {
	return s.setLike(uid, postID, false)
}

func (s *BlogStore) setLike(uid, postID uint, liked bool) (LikeResult, error) {
	var result LikeResult
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.requirePublicPost(tx, postID); err != nil {
			return err
		}

		var changed int64
		if liked {
			created := tx.Clauses(clause.OnConflict{DoNothing: true}).
				Create(&modle.BlogLike{BlogPostID: postID, UserUID: uid})
			if created.Error != nil {
				return created.Error
			}
			changed = created.RowsAffected
		} else {
			deleted := tx.Where("blog_post_id = ? AND user_uid = ?", postID, uid).
				Delete(&modle.BlogLike{})
			if deleted.Error != nil {
				return deleted.Error
			}
			changed = deleted.RowsAffected
		}

		if changed > 0 {
			countChange := gorm.Expr("like_count + 1")
			if !liked {
				countChange = gorm.Expr("CASE WHEN like_count > 0 THEN like_count - 1 ELSE 0 END")
			}
			updated := tx.Model(&modle.BlogPost{}).
				Where("id = ? AND status = ? AND visibility = ?", postID, "published", "public").
				UpdateColumn("like_count", countChange)
			if updated.Error != nil {
				return updated.Error
			}
			if liked && updated.RowsAffected == 0 {
				return gorm.ErrRecordNotFound
			}
		}

		var post modle.BlogPost
		if err := tx.Select("like_count").First(&post, postID).Error; err != nil {
			return err
		}
		result = LikeResult{LikeCount: post.LikeCount, IsLiked: liked}
		return nil
	})
	return result, err
}

func (s *BlogStore) Delete(uid, postID uint) error {
	result := s.db.Where("uid = ? AND id = ?", uid, postID).
		Delete(&modle.BlogPost{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
