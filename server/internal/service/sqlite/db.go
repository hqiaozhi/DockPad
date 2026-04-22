package sqlite

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/urfave/cli/v3"
	"golang.org/x/crypto/bcrypt"
)

type MySQLer interface {
	SetDebug(debug bool)
	InitSQLite()
	IintTable(cmd *cli.Command)
}

type SQLite struct {
	ctx   context.Context
	debug bool
	Link  string
}

func New(ctx context.Context) MySQLer {
	link, err := g.Cfg().Get(ctx, "database.default.link")
	if err != nil {
		panic(err)
	}
	SQLite := &SQLite{
		ctx:   ctx,
		debug: false,
		Link:  link.String(),
	}
	return SQLite
}

func (s *SQLite) SetDebug(debug bool) {
	s.debug = debug
}

func (s *SQLite) InitSQLite() {
	dbConfig := gdb.ConfigNode{
		Link:  s.Link,
		Debug: s.debug,
	}
	err := gdb.AddConfigNode("default", dbConfig)
	if err != nil {
		g.Log().Warningf(s.ctx, "init sqlite failed, err: %v", err)
	}
}

func (s *SQLite) IintTable(cmd *cli.Command) {
	db := g.DB("default")
	username := cmd.String("username")
	password := cmd.String("password")
	passwordHash, err := HashPassword(password)
	if err != nil {
		g.Log().Warningf(s.ctx, "init password hash failed, err: %v", err)
	}
	getCreateDefaultUserSql, args := getCreateDefaultUserSql(username, passwordHash, true)

	// 使用函数切片管理
	tableSqls := []func() string{
		getUserSql,
	}
	count := 0
	for _, sqlFunc := range tableSqls {
		_, err := db.Exec(s.ctx, sqlFunc())
		if err != nil {
			g.Log().Warningf(s.ctx, "init table failed, err: %v", err)
		}
		count++
		g.Log().Infof(s.ctx, "init table success, table count: %d", count)
	}
	// 执行创建默认用户SQL
	_, err = db.Exec(s.ctx, getCreateDefaultUserSql, args...)
	if err != nil {
		g.Log().Warningf(s.ctx, "create default user failed, err: %v", err)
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
