package transform

import "time"

// TransformPosts takes raw posts and returns transformed Records
func TransformPosts(posts []Post, source string) []Record {
	now := time.Now().UTC()
	records := make([]Record, len(posts))
	for i, post := range posts {
		records[i] = Record{
			Post:   post,
			Source: source,
			// Add other fields as needed
			IngestedAt: now,
		}
	}
	return records
}
