package main

import (
	"flag"
	"fmt"
	"os"

	"go-passvault/internal/vault"
)

var storePath = "passvault.dat"

func run() error {
	key := flag.String("k", "", "主密钥")
	add := flag.String("add", "", "添加条目名")
	user := flag.String("user", "", "用户名（配合 -add）")
	passwd := flag.String("pass", "", "密码（配合 -add）")
	note := flag.String("note", "", "备注（配合 -add）")
	get := flag.String("get", "", "查看条目")
	list := flag.Bool("list", false, "列出所有条目名")
	rm := flag.String("rm", "", "删除条目")
	flag.Parse()

	if *key == "" {
		return fmt.Errorf("请用 -k 提供主密钥")
	}

	s, err := vault.Load(storePath, *key)
	if err != nil {
		return err
	}

	switch {
	case *add != "":
		if *passwd == "" {
			return fmt.Errorf("-add 需要配合 -pass")
		}
		s.Add(*add, *user, *passwd, *note)
		s.Save()
		fmt.Printf("已添加: %s\n", *add)
	case *get != "":
		e, ok := s.Get(*get)
		if !ok {
			fmt.Println("没找到")
		} else {
			fmt.Printf("名称: %s\n用户名: %s\n密码: %s\n备注: %s\n", e.Name, e.Username, e.Password, e.Note)
		}
	case *rm != "":
		if s.Delete(*rm) {
			s.Save()
			fmt.Printf("已删除: %s\n", *rm)
		} else {
			fmt.Println("没找到")
		}
	case *list:
		for _, name := range s.List() {
			fmt.Println(name)
		}
	default:
		for _, name := range s.List() {
			fmt.Println(name)
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
