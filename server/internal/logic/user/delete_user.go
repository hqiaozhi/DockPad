package user

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"DockPad/internal/dao"
)

func (u *User) DeleteUser(ctx context.Context, id uint64) error {
	user, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, id).One()
	if err != nil {
		return err
	}
	if user == nil {
		return gerror.NewCode(gcode.CodeNotFound, "用户不存在")
	}

	_, err = dao.PracticeRecord.Ctx(ctx).Where(dao.PracticeRecord.Columns().UserId, id).Delete()
	if err != nil {
		return err
	}

	_, err = dao.WrongQuestion.Ctx(ctx).Where(dao.WrongQuestion.Columns().UserId, id).Delete()
	if err != nil {
		return err
	}

	_, err = dao.FavoriteQuestion.Ctx(ctx).Where(dao.FavoriteQuestion.Columns().UserId, id).Delete()
	if err != nil {
		return err
	}

	_, err = dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, id).Delete()
	return err
}
