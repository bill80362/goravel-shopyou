package seeders

type DatabaseSeeder struct{}

func (r *DatabaseSeeder) Signature() string {
	return "DatabaseSeeder"
}

func (r *DatabaseSeeder) Run() error {
	return nil
}
