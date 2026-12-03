package store

import (
	"blog/modle"

	"gorm.io/gorm"
)

type UserStore struct {
	db *gorm.DB
}

func NewUserStore(db *gorm.DB) *UserStore {
	return &UserStore{db: db}
}

// 创建新用户
func (s *UserStore) CreateNewUser(u *modle.User) error {
	return s.db.Create(u).Error
}

// 修改密码
func (s *UserStore) UpdatePassword(userID uint, password string) error {
	return s.db.Model(&modle.User{}).
		Where("uid = ?", userID).
		Update("password", password).Error
}

func (s *UserStore) GetUserByUserName(userName string) (*modle.User, error) {
	var u modle.User
	if err := s.db.Where("user_name = ?", userName).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *UserStore) GetUrlByUserID(uid uint) (string, error) {
	var u modle.User
	if err := s.db.
		Select("avatar_url").Where("uid = ?", uid).First(&u).Error; err != nil {
		return "", err
	}
	return u.AvatarURL, nil
}

func (s *UserStore) IsUserNameExists(userName string) (bool, error) {
	var count int64
	if err := s.db.Model(&modle.User{}).
		Where("user_name = ?", userName).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

type UserProfile struct {
	UID       uint   `json:"uid" gorm:"column:uid"`
	UserName  string `json:"username" gorm:"column:user_name"`
	Signature string `json:"signature" gorm:"column:gexingqianming"`
	AvatarURL string `json:"avatar_url" gorm:"column:avatar_url"`
}

func (s *UserStore) GetProfile(uid uint) (*UserProfile, error) {
	var profile UserProfile
	if err := s.db.Model(&modle.User{}).
		Select("uid", "user_name", "gexingqianming", "avatar_url").
		Where("uid = ?", uid).Take(&profile).Error; err != nil {
		return nil, err
	}
	return &profile, nil
}

func (s *UserStore) UpdateSignature(uid uint, signature string) error {
	return s.db.Model(&modle.User{}).
		Where("uid = ?", uid).
		Update("gexingqianming", signature).Error
}

func (s *UserStore) UpdateAvatar(uid uint, avatarURL string) error {
	return s.db.Model(&modle.User{}).
		Where("uid = ?", uid).
		Update("avatar_url", avatarURL).Error
}
