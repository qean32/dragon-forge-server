package model

type Dialogue struct {
	IdType
	Title       string `gorm:"not null"`
	Description string
	Context     string
	Revision    int32 `gorm:"not null"`
	StartId     int32
	Timestamps
}

type DialogueNode struct {
	IdType
	DialogueId int32     `gorm:"index;not null"`
	Dialogue   *Dialogue `gorm:"constraint:OnDelete:CASCADE"`
	Speaker    int32
	Text       string `gorm:"not null"`
	Kind       int32
	Outcome    string
	X          float64
	Y          float64
}

type DialogueEdge struct {
	IdType
	DialogueId int32         `gorm:"index;not null"`
	SourceId   int32         `gorm:"index;not null"`
	TargetId   int32         `gorm:"index;not null"`
	Source     *DialogueNode `gorm:"foreignKey:SourceId;constraint:OnDelete:CASCADE"`
	Target     *DialogueNode `gorm:"foreignKey:TargetId;constraint:OnDelete:CASCADE"`
	Label      string        `gorm:"not null"`
	Ordinal    int
}
