package commands

import (
	"os/user"
	"time"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"

	"goravel/app/facades"
	"goravel/app/repositories"
	"goravel/app/services"
)

type AdminUnlockCommand struct{}

func (r *AdminUnlockCommand) Signature() string {
	return "admin:unlock"
}

func (r *AdminUnlockCommand) Description() string {
	return "解除管理員登入鎖定"
}

func (r *AdminUnlockCommand) Extend() command.Extend {
	return command.Extend{}
}

func (r *AdminUnlockCommand) Handle(ctx console.Context) error {
	account, err := ctx.Ask("管理員帳號")
	if err != nil {
		return err
	}
	database := facades.DB()
	audit := services.NewAdminSecurityEventService(
		repositories.NewAdminSecurityEventRepository(database),
		time.Now,
	)
	service := services.NewAdminMaintenanceService(database, facades.Hash(), audit, time.Now)
	if err := service.Unlock(account, currentOperator()); err != nil {
		ctx.Warning("管理員登入鎖定解除失敗")
		return err
	}
	ctx.Success("管理員登入鎖定解除完成")
	return nil
}

func currentOperator() string {
	current, err := user.Current()
	if err != nil || current.Username == "" {
		return "host"
	}
	return current.Username
}
