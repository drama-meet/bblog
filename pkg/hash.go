package pkg

import "golang.org/x/crypto/bcrypt"

// 将明文密码转成哈希值
func HashPassword(pwd string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// 对比明文密码与数据库中存储的 hash 值是否匹配。
func ComparePassword(hash string, pwd string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pwd)) == nil
}
