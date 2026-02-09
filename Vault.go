package The_show

import "database/sql"

// Question represents a single entry in "The Vault"
type Question struct {
	ID           int            `json:"id"`
	Genre        string         `json:"genre"`      // e.g., "History", "Tech", "Islamic"
	Difficulty   int            `json:"difficulty"` // 1 (Easy) to 3 (Hard)
	QuestionText string         `json:"question_text"`
	AnswerText   string         `json:"answer_text"`
	MediaURL     sql.NullString `json:"media_url"` // Optional: Image/Audio link
	IsUsed       bool           `json:"is_used"`   // To prevent repeats
}

// CreateQuestion adds a new question to the DB
func CreateQuestion(db *sql.DB, q Question) error {
	query := `
        INSERT INTO questions (genre, difficulty, question_text, answer_text, media_url)
        VALUES ($1, $2, $3, $4, $5)`

	_, err := db.Exec(query, q.Genre, q.Difficulty, q.QuestionText, q.AnswerText, q.MediaURL)
	return err
}
