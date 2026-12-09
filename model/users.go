package model

type User struct {
	ID           uint        `json:"id" gorm:"primaryKey"`
	Uid          string      `json:"-"` // UserID as specified by OIDC OP
	Username     string      `json:"username"`
	Magic        *string     `json:"-"`
	Group        *uint       `json:"group"`
	Ordering     *uint       `json:"ordering"`
	EthicsAgreed bool        `json:"-"`
	Settings     Settings    `json:"-" gorm:"constraint:OnDelete:CASCADE"`
	Subjects     []Subject   `json:"-" gorm:"constraint:OnDelete:CASCADE"`
	Subtopics    []Subtopic  `json:"-" gorm:"constraint:OnDelete:CASCADE"`
	Assets       []Asset     `json:"-" gorm:"constraint:OnDelete:CASCADE"`
	Flashcards   []Flashcard `json:"-" gorm:"constraint:OnDelete:CASCADE"`
	Chats        []Chat      `json:"-" gorm:"constraint:OnDelete:CASCADE"`
}
