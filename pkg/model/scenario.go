package model

type Scenario struct {
	IdType
	Title       string `gorm:"not null"`
	Description string
	Revision    int32 `gorm:"not null"`
	Timestamps
}

type Chapter struct {
	IdType
	ScenarioId int32     `gorm:"index;not null"`
	Scenario   *Scenario `gorm:"constraint:OnDelete:CASCADE"`
	Title      string    `gorm:"not null"`
	Position   int32     `gorm:"not null"`
	FileKey    string    `gorm:"not null"`
}

type ChapterCard struct {
	ChapterId int32    `gorm:"primaryKey;autoIncrement:false"`
	CardId    int32    `gorm:"primaryKey;autoIncrement:false;index"`
	Chapter   *Chapter `gorm:"constraint:OnDelete:CASCADE"`
	Card      *Card    `gorm:"constraint:OnDelete:CASCADE"`
}
