package database

import ( 
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
}

type Device struct {
	gorm.Model
}	