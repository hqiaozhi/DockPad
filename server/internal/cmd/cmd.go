package cmd

import (
	"context"
	"fmt"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/urfave/cli/v3"
)

type CMD struct {
	ctx      context.Context
	Version  string
	CommitID string
}

func New(ctx context.Context, version string, commit_id string) (cmd *CMD) {
	return &CMD{
		ctx:      ctx,
		Version:  version,
		CommitID: commit_id,
	}
}

func (m *CMD) App() *cli.Command {
	return &cli.Command{
		Name:  "DockPad",
		Usage: "DockPad Server",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "version",
				Value:   false,
				Aliases: []string{"v"},
				Usage:   "show version",
			},
			&cli.BoolFlag{
				Name:    "debug",
				Value:   false,
				Aliases: []string{"d"},
				Usage:   "debug mode",
			},
		},
		Commands: []*cli.Command{
			// 启动服务器
			NewServer().Run(),
			// 初始化数据库
			NewInitDB().Run(),
		},
		Action: m.runRoot,
	}
}

func (m *CMD) runRoot(ctx context.Context, cmd *cli.Command) error {
	if cmd.Bool("version") {
		fmt.Println("DockPad - a Interview Hub Server")
		fmt.Printf("Version: %s\n", m.Version)
		fmt.Printf("Commit ID: %s\n", m.CommitID)
		return nil
	}

	if cmd.Bool("debug") {
		err := g.Log().SetLevelStr("debug")
		if err != nil {
			return err
		}
		g.SetDebug(true)
	}

	return cli.ShowSubcommandHelp(cmd)
}
