//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	password := "admin123"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("生成密码哈希失败:", err)
		return
	}
	fmt.Printf("密码: %s\n", password)
	fmt.Printf("哈希: %s\n", string(hash))
	fmt.Printf("长度: %d\n", len(string(hash)))
}
