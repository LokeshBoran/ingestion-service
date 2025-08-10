package transform

import "time"

// Post represents the placeholder API data
type Post struct {
    UserID int    `json:"userId"`
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Body   string `json:"body"`
}

// Record represents the transformed data
// including ingested_at and source
type Record struct {
    Post       Post      `json:"post"`
    IngestedAt time.Time `json:"ingested_at"`
    Source     string    `json:"source"`
}