package entity

import "github.com/ynvara/veltris-service/internal/database"

// Entity represents an entity record in the entities table.
type Entity struct {
	database.BaseModel
	Name string `gorm:"type:varchar(255);not null"`
	Slug string `gorm:"type:varchar(255);uniqueIndex;not null"`
	Cors string `gorm:"type:text;not null"`
	Key  string `gorm:"type:varchar(255);uniqueIndex;not null"`
}

// TableName overrides the default table name.
func (Entity) TableName() string {
	return "entities"
}
