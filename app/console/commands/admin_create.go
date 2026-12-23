package commands

import (
	"time"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"

	"goravel/app/facades"
	"goravel/app/repositories"
	"goravel/app/services"
)

type AdminCreateCommand struct{}

func (r *AdminCreateCommand) Signature() string {
	return "admin:create"
}

func (r *AdminCreateCommand) Description() string {
	return "建立唯一管理員"
}

func (r *AdminCreateCommand) Extend() command.Extend {
	return command.Extend{}
}

func (r *AdminCreateCommand) Handle(ctx console.Context) error {
	account, err := ctx.Ask("管理員帳號")
	if err != nil {
		return err
	}
	password, err := ctx.Secret("管理員密碼")
	if err != nil {
		return err
	}
	database := facades.DB()
	audit := services.NewAdminSecurityEventService(
		repositories.NewAdminSecurityEventRepository(database),
		time.Now,
	)
	service := services.NewAdminMaintenanceService(database, facades.Hash(), audit, time.Now)
	operator := currentOperator()
	_, err = service.CreateAdmin(account, password, operator)
	if err != nil {
		ctx.Warning("管理員建立失敗")
		return err
	}
	ctx.Success("管理員建立完成")
	return nil
}
