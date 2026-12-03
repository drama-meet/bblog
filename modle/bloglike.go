package modle

import "time"

type BlogLike struct {
	ID         uint `gorm:"primaryKey;autoIncrement"`
	BlogPostID uint `gorm:"not null;uniqueIndex:uidx_blog_likes_post_user,priority:1"`
	UserUID    uint `gorm:"column:user_uid;not null;uniqueIndex:uidx_blog_likes_post_user,priority:2"`
	CreatedAt  time.Time
	User       *User `json:"-" gorm:"foreignKey:UserUID;references:UID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}
