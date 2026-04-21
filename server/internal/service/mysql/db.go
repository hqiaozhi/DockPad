package mysql

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/bcrypt"
)

type MySQLer interface {
	SetDebug(debug bool)
	InitMySQL()
	IintTable()
}

type MySQL struct {
	ctx   context.Context
	debug bool
	Link  string
}

func New(ctx context.Context) MySQLer {
	link, err := g.Cfg().Get(ctx, "database.default.link")
	if err != nil {
		panic(err)
	}
	MySQL := &MySQL{
		ctx:   ctx,
		debug: false,
		Link:  link.String(),
	}
	return MySQL
}

func (s *MySQL) SetDebug(debug bool) {
	s.debug = debug
}

func (s *MySQL) InitMySQL() {
	dbConfig := gdb.ConfigNode{
		Link:  s.Link,
		Debug: s.debug,
	}
	err := gdb.AddConfigNode("default", dbConfig)
	if err != nil {
		panic(err)
	}
}

func (s *MySQL) IintTable() {
	db := g.DB("default")
	passwordHash, err := HashPassword("admin123")
	if err != nil {
		panic(err)
	}
	getCreateDefaultUserSql := getCreateDefaultUserSql("admin", passwordHash, true)

	// 使用函数切片管理
	tableSqls := []func() string{
		getUserSql,
		GetCategorySql,
		GetQuestionBankSql,
		GetQuestionSql,
		GetQuestionOptionSql,
		GetPracticeRecordSql,
		GetWrongQuestionSql,
		GetFavoriteQuestionSql,
	}
	count := 0
	for _, sqlFunc := range tableSqls {
		_, err := db.Exec(s.ctx, sqlFunc())
		if err != nil {
			g.Log().Error(s.ctx, err)
		}
		count++
		g.Log().Infof(s.ctx, "init table success, table count: %d", count)
	}
	// 执行创建默认用户SQL
	_, err = db.Exec(s.ctx, getCreateDefaultUserSql)
	if err != nil {
		g.Log().Error(s.ctx, err)
	}
	g.Log().Infof(s.ctx, "create default user success, username: admin, password: admin123")
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPassword(password, hashPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(password))
	return err == nil
}
