package commands

import (
	"time"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"

	"goravel/app/facades"
	"goravel/app/repositories"
	"goravel/app/services"
)

type AdminResetPasswordCommand struct{}

func (r *AdminResetPasswordCommand) Signature() string {
	return "admin:reset-password"
}

func (r *AdminResetPasswordCommand) Description() string {
	return "重設管理員密碼"
}

func (r *AdminResetPasswordCommand) Extend() command.Extend {
	return command.Extend{}
}

func (r *AdminResetPasswordCommand) Handle(ctx console.Context) error {
	account, err := ctx.Ask("管理員帳號")
	if err != nil {
		return err
	}
	password, err := ctx.Secret("新管理員密碼")
	if err != nil {
		return err
	}
	database := facades.DB()
	audit := services.NewAdminSecurityEventService(
		repositories.NewAdminSecurityEventRepository(database),
		time.Now,
	)
	service := services.NewAdminMaintenanceService(database, facades.Hash(), audit, time.Now)
	if err := service.ResetPassword(account, password, currentOperator()); err != nil {
		ctx.Warning("管理員密碼重設失敗")
		return err
	}
	ctx.Success("管理員密碼重設完成")
	return nil
}
