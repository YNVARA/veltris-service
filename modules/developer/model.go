package developer

import "github.com/ynvara/veltris-service/internal/database"

// Developer represents a developer record in the developers table.
type Developer struct {
	database.BaseModel
	Name         string `gorm:"type:varchar(255);not null"`
	Email        string `gorm:"type:varchar(255);uniqueIndex;not null"`
	PasswordHash string `gorm:"type:text;not null"`
}

// TableName overrides the default table name.
func (Developer) TableName() string {
	return "developers"
}
