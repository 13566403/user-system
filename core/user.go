package core

import (
	"fmt"
	// 导入 utils 模块（使用声明的远程路径，实际通过 replace 指向本地）
	"github.com/13566403/user-system/utils"
)

// User 用户结构体
type User struct {
	Name string
	Age  int
}

// FormatName 格式化用户名称（调用 utils.ToUpper）
func (u *User) FormatName() string {
	return fmt.Sprintf("USER_%s", utils.ToUpper(u.Name))
}

// NewUser 创建用户实例（工厂函数）
func NewUser(name string, age int) *User {
	if age < 0 {
		age = 0
	}
	return &User{Name: name, Age: age}
}
