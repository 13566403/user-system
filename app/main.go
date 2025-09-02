package main

import (
	"fmt"
	"github.com/13566403/user-system/core"
)

func main() {
	// 1. 通过 core 模块创建用户
	user := core.NewUser("zhang san", 25)

	// 2. 调用 core 方法格式化名称
	fmt.Printf("用户信息：\n")
	fmt.Printf("  原始名称：%s\n", user.Name)
	fmt.Printf("  格式化名称：%s\n", user.FormatName())
	fmt.Printf("  年龄：%d\n", user.Age)
}
