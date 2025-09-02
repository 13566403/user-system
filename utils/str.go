package utils

// ToUpper 字符串转大写（公开函数：首字母大写）
func ToUpper(s string) string {
	result := ""
	for _, c := range s {
		if c >= 'a' && c <= 'z' {
			result += string(c - 32) // ASCII 码转换
		} else {
			result += string(c)
		}
	}
	return result
}

// ToLower 字符串转小写（新增功能，后续用于迭代）
func ToLower(s string) string {
	result := ""
	for _, c := range s {
		if c >= 'A' && c <= 'Z' {
			result += string(c + 32)
		} else {
			result += string(c)
		}
	}
	return result
}
