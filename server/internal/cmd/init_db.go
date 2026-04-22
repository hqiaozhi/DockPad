package cmd

import (
	"DockPad/internal/service"
	"context"

	"github.com/urfave/cli/v3"
)

type InitDB struct {
}

func NewInitDB() *InitDB {
	return &InitDB{}
}
func (m *InitDB) Run() *cli.Command {
	return &cli.Command{
		Name:   "migrate",
		Usage:  "Migrate the database",
		Action: m.InitDBAction,
	}
}

func (m *InitDB) InitDBAction(ctx context.Context, cmd *cli.Command) error {
	// 初始化数据库
	SVC := service.NewService(ctx, cmd)
	SVC.MySQL.SetDebug(cmd.Bool("debug"))
	SVC.MySQL.IintTable()
	return nil
}
