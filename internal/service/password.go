// Package service chứa nghiệp vụ dùng chung, không phụ thuộc HTTP hay DB.
package service

import "golang.org/x/crypto/bcrypt"

// MaxPasswordBytes là giới hạn của bcrypt: phần dài hơn không được băm.
const MaxPasswordBytes = 72

// HashPassword băm mật khẩu bằng bcrypt (có salt sẵn).
func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b), err
}

// CheckPassword so mật khẩu với hash đã lưu.
func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

// dummyHash được tính sẵn lúc khởi động, cùng cost với hash thật. Tính lười
// sẽ khiến lần đăng nhập đầu tiên với email lạ chậm gấp đôi.
var dummyHash = mustHash("dummy password for timing")

func mustHash(pw string) string {
	h, err := HashPassword(pw)
	if err != nil {
		panic(err)
	}
	return h
}

// CheckDummyPassword tốn thời gian như một lần kiểm tra thật. Gọi khi email
// không tồn tại để kẻ tấn công không dò được email qua thời gian phản hồi.
func CheckDummyPassword(pw string) {
	CheckPassword(dummyHash, pw)
}
