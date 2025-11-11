package models

type Ticket struct {
	ID          uint   `gorm:"primaryKey"`
	UserID      string `gorm:"not null;index"`
	ChannelID   string `gorm:"not null;uniqueIndex"`
	Status      string `gorm:"default:'open'"`
	CreatedAt   int64
	ClosedAt    int64
}