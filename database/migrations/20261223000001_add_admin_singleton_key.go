package migrations

import "goravel/app/facades"

type M20261223000001AddAdminSingletonKey struct{}

func (r *M20261223000001AddAdminSingletonKey) Signature() string {
	return "20261223000001_add_admin_singleton_key"
}

func (r *M20261223000001AddAdminSingletonKey) Up() error {
	if !facades.Schema().HasTable("admins") {
		return nil
	}
	if facades.Schema().HasColumn("admins", "singleton_key") {
		return nil
	}
	return facades.DB().Statement(
		"ALTER TABLE `admins` " +
			"ADD COLUMN `singleton_key` VARCHAR(32) NOT NULL DEFAULT 'only-admin', " +
			"ADD UNIQUE INDEX `admins_singleton_key_unique` (`singleton_key`)",
	)
}

func (r *M20261223000001AddAdminSingletonKey) Down() error {
	if !facades.Schema().HasTable("admins") ||
		!facades.Schema().HasColumn("admins", "singleton_key") {
		return nil
	}
	return facades.DB().Statement(
		"ALTER TABLE `admins` DROP INDEX `admins_singleton_key_unique`, DROP COLUMN `singleton_key`",
	)
}
