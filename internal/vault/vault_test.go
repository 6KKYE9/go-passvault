package vault

import (
	"testing"
)

func TestAddAndGet(t *testing.T) {
	s := testStore(t)
	s.Add("github", "admin", "secret123", "main account")
	e, ok := s.Get("github")
	if !ok || e.Username != "admin" || e.Password != "secret123" {
		t.Fatal("get 结果不对")
	}
}

func TestList(t *testing.T) {
	s := testStore(t)
	s.Add("a", "u", "p", "")
	s.Add("b", "u", "p", "")
	if len(s.List()) != 2 {
		t.Fatal("应有 2 条")
	}
}

func TestDelete(t *testing.T) {
	s := testStore(t)
	s.Add("x", "u", "p", "")
	if !s.Delete("x") {
		t.Fatal("删除应成功")
	}
	if s.Delete("x") {
		t.Fatal("重复删除应失败")
	}
}

func TestSaveReload(t *testing.T) {
	p := t.TempDir() + "/vault.dat"
	s, _ := Load(p, "mypassword")
	s.Add("test", "user", "pass", "")
	s.Save()

	s2, err := Load(p, "mypassword")
	if err != nil {
		t.Fatal(err)
	}
	_, ok := s2.Get("test")
	if !ok {
		t.Fatal("重新加载后数据应一致")
	}
}

func TestWrongPassword(t *testing.T) {
	p := t.TempDir() + "/vault.dat"
	s, _ := Load(p, "mypassword")
	s.Add("x", "u", "p", "")
	s.Save()

	_, err := Load(p, "wrongpass")
	if err == nil {
		t.Fatal("错误密码应报错")
	}
}

func testStore(t *testing.T) *Store {
	t.Helper()
	s, _ := Load(t.TempDir()+"/vault.dat", "testkey")
	return s
}
