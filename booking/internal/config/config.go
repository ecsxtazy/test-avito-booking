package config

import "os"

var (
	DB_URL           = os.Getenv("DB_URL")
	JWT_SECRET       = os.Getenv("JWT_SECRET")
	DUMMY_UUID_USER  = os.Getenv("DUMMY_UUID_USER")
	DUMMY_UUID_ADMIN = os.Getenv("DUMMY_UUID_ADMIN")
)
