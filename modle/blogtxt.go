package modle

import "time"

type BlogPost struct {
	ID         uint       `json:"id" gorm:"primaryKey;autoIncrement"`
	UID        uint       `json:"-" gorm:"column:uid;not null;index:idx_blog_posts_uid_updated,priority:1"`
	Title      string     `json:"title" gorm:"size:200;not null"`
	Excerpt    string     `json:"excerpt" gorm:"size:500;not null;default:''"`
	Content    string     `json:"content" gorm:"type:longtext;not null"`
	Status     string     `json:"status" gorm:"size:16;not null;default:draft;index:idx_blog_posts_status_visibility,priority:1"`
	Visibility string     `json:"visibility" gorm:"size:16;not null;default:private;index:idx_blog_posts_status_visibility,priority:2"`
	LikeCount  uint64     `json:"like_count" gorm:"not null;default:0;index:idx_blog_posts_like_count"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" gorm:"index:idx_blog_posts_uid_updated,priority:2"`
	Likes      []BlogLike `json:"-" gorm:"foreignKey:BlogPostID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}
