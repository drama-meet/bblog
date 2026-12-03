package modle

import "time"

type User struct {
	UID       uint `gorm:"column:uid;primaryKey;autoIncrement"`
	UserName  string
	Password  string
	CreatedAt time.Time
	Signature string     `gorm:"column:gexingqianming;size:300;not null;default:''"`
	AvatarURL string     `gorm:"size:255;not null;default:''"`
	Blogs     []BlogPost `json:"-" gorm:"foreignKey:UID;references:UID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}
