package render

import (
	"encoding/json"

	"github.com/trynewthin/gitdoc/internal/git"
)

// ToJSON converts any git result to JSON format.
func ToJSON(v interface{}) (string, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// LogToJSON renders log entries as JSON.
func LogToJSON(entries []git.LogEntry) (string, error) {
	return ToJSON(entries)
}

// DiffToJSON renders diff result as JSON.
func DiffToJSON(result *git.DiffResult) (string, error) {
	return ToJSON(result)
}

// StatusToJSON renders status result as JSON.
func StatusToJSON(result *git.StatusResult) (string, error) {
	return ToJSON(result)
}

// ShowToJSON renders show result as JSON.
func ShowToJSON(result *git.ShowResult) (string, error) {
	return ToJSON(result)
}

// BlameToJSON renders blame result as JSON.
func BlameToJSON(result *git.BlameResult) (string, error) {
	return ToJSON(result)
}

// CommitToJSON renders commit result as JSON.
func CommitToJSON(result *git.CommitResult) (string, error) {
	return ToJSON(result)
}

// BranchToJSON renders branch result as JSON.
func BranchToJSON(result *git.BranchResult) (string, error) {
	return ToJSON(result)
}

// MergeToJSON renders merge result as JSON.
func MergeToJSON(result *git.MergeResult) (string, error) {
	return ToJSON(result)
}
