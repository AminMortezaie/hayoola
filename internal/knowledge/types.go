package knowledge

import (
	"errors"
	"strings"
	"time"
)

type Status string

const (
	Pending  Status = "pending"
	Verified Status = "verified"
	Rejected Status = "rejected"
)

var Categories = map[string]bool{"concept": true, "explanation": true, "engineering_principle": true, "architecture_decision": true, "code_example": true, "correction": true, "lesson_learned": true}

type Document struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Type      string    `json:"type"`
	Category  string    `json:"category"`
	Tags      []string  `json:"tags"`
	Source    string    `json:"source,omitempty"`
	Content   string    `json:"content"`
	Status    Status    `json:"verification_status"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateRequest struct {
	Title    string   `json:"title"`
	Type     string   `json:"type"`
	Category string   `json:"category"`
	Tags     []string `json:"tags"`
	Source   string   `json:"source"`
	Content  string   `json:"content"`
}

func ValidateCreate(r CreateRequest) error {
	if strings.TrimSpace(r.Title) == "" || strings.TrimSpace(r.Content) == "" || !Categories[r.Type] {
		return errors.New("title, content and a supported type are required")
	}
	return nil
}

func validStatus(s Status) bool { return s == Pending || s == Verified || s == Rejected }

func ValidateUpdate(r UpdateRequest) error {
	if r.Title != nil && strings.TrimSpace(*r.Title) == "" || r.Content != nil && strings.TrimSpace(*r.Content) == "" {
		return errors.New("title and content cannot be empty")
	}
	if r.Type != nil && !Categories[*r.Type] {
		return errors.New("unsupported type")
	}
	if r.Category != nil && strings.TrimSpace(*r.Category) == "" {
		return errors.New("category cannot be empty")
	}
	return nil
}

func ValidateVerificationStatus(status Status) error {
	if status != Verified && status != Rejected {
		return errors.New("status must be verified or rejected")
	}
	return nil
}

type UpdateRequest struct {
	Title    *string   `json:"title"`
	Type     *string   `json:"type"`
	Category *string   `json:"category"`
	Tags     *[]string `json:"tags"`
	Source   *string   `json:"source"`
	Content  *string   `json:"content"`
}

type SearchRequest struct {
	Query        string `json:"query"`
	VerifiedOnly *bool  `json:"verified_only"`
	Limit        int    `json:"limit"`
}
type SearchHit struct {
	Document Document `json:"document"`
	Score    float64  `json:"score"`
	Chunk    string   `json:"chunk,omitempty"`
}
