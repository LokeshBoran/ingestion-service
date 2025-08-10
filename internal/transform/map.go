package transform

// ToRecordMap converts []Record to []map[string]interface{} (map)
func ToRecordMap(records []Record) []map[string]interface{} {
	out := make([]map[string]interface{}, len(records))
	for i, r := range records {
		m := map[string]interface{}{
			"post":        r.Post,
			"source":      r.Source,
			"ingested_at": r.IngestedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
		out[i] = m
	}
	return out
}
