package models

type User struct {
	BaseModel

	Name              string `gorm:"size:100;not null;index"`
	Email             string `gorm:"size:100;unique;not null"`
	Password          string `gorm:"size:255;not null"`
	UserTypeID        uint   `gorm:"index"`
	ResetToken        string `gorm:"size:255;index"`
	EmailVerified     bool   `gorm:"default:false;index"`
	VerificationToken string `gorm:"size:255;index"`
	Provider          string `gorm:"size:50;index"`
	ProviderID        string `gorm:"size:100;index"`

	UserType UserType `gorm:"foreignKey:UserTypeID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

func (User) TableName() string {
	return "users"
}
