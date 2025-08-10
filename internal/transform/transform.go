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

// TransformPosts takes raw posts and returns transformed Records
func TransformPosts(posts []Post, source string) []Record {
    now := time.Now().UTC()
    records := make([]Record, len(posts))
    for i, p := range posts {
        records[i] = Record{
            Post:       p,
            IngestedAt: now,
            Source:     source,
        }
    }
    return records
}