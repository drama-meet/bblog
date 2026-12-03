package modle

import "time"

type BlogComment struct {
	ID         uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	BlogPostID uint      `json:"blog_post_id" gorm:"not null;index"`
	UserUID    uint      `json:"user_uid" gorm:"not null;index"`
	Content    string    `json:"content" gorm:"type:varchar(2000);not null"`
	CreatedAt  time.Time `json:"created_at"`
	Post       BlogPost  `json:"-" gorm:"foreignKey:BlogPostID;references:ID;constraint:OnDelete:CASCADE"`
	User       User      `json:"-" gorm:"foreignKey:UserUID;references:UID;constraint:OnDelete:CASCADE"`
}
