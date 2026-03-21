package config

import "os"

var (
	DB_URL          = os.Getenv("DB_URL")
	JWT_SECRET      = os.Getenv("JWT_SECRET")
	DUMMY_JWT_USER  = os.Getenv("DUMMY_JWT_USER")
	DUMMY_JWT_ADMIN = os.Getenv("DUMMY_JWT_ADMIN")
)
