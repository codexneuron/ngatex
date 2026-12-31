package storage

import "fmt"

// NewProvider creates a storage provider based on the driver name.
func NewProvider(driver string) (Provider, error) {
	switch driver {
	case "sqlite":
		return NewSQLiteProvider(), nil
	case "postgres", "postgresql":
		return NewPostgresProvider(), nil
	case "mysql":
		return NewMySQLProvider(), nil
	case "mssql", "sqlserver":
		return NewMSSQLProvider(), nil
	default:
		return nil, fmt.Errorf("unknown storage driver: %q", driver)
	}
}
