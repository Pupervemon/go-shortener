package base62

import "strings"

const charset = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// Encode ID 转 短码
func Encode(num uint64) string {
	if num == 0 {
		return "0"
	}
	var sb strings.Builder
	for num > 0 {
		rem := num % 62
		sb.WriteByte(charset[rem])
		num = num / 62
	}
	chars := []byte(sb.String())
	for i, j := 0, len(chars)-1; i < j; i, j = i+1, j-1 {
		chars[i], chars[j] = chars[j], chars[i]
	}
	return string(chars)
}

// Decode 将短码字符串还原为 ID (e.g., "abc" -> 12345)
func Decode(token string) uint64 {
	var num uint64
	for i := 0; i < len(token); i++ {
		pos := strings.IndexByte(charset, token[i])
		if pos == -1 {
			return 0 // 非法字符
		}
		num = num*62 + uint64(pos)
	}
	return num
}
