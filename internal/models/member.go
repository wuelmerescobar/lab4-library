package models

import (
	"net/mail"
	"strings"
	"time"
)

type Member struct {
	MemberID         int64     `json:"member_id"`
	MembershipTypeID int64     `json:"membership_type_id"`
	HomeBranchID     int64     `json:"home_branch_id"`
	CardNumber       string    `json:"card_number"`
	FirstName        string    `json:"first_name"`
	LastName         string    `json:"last_name"`
	Email            string    `json:"email"`
	Phone            *string   `json:"phone,omitempty"`
	Address          *string   `json:"address,omitempty"`
	Status           string    `json:"status"`
	JoinedAt         time.Time `json:"joined_at"`
	ExpiresAt        time.Time `json:"expires_at"`
}

// POST + PUT (full update) — all fields required
type MemberInput struct {
	MembershipTypeID int64  `json:"membership_type_id"`
	HomeBranchID     int64  `json:"home_branch_id"`
	CardNumber       string `json:"card_number"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	Email            string `json:"email"`
	Phone            string `json:"phone"`
	Address          string `json:"address"`
	Status           string `json:"status"`
	ExpiresAt        string `json:"expires_at"` // RFC3339 string from JSON
}

func (in MemberInput) Validate() map[string]string {
	errs := map[string]string{}

	if in.MembershipTypeID <= 0 {
		errs["membership_type_id"] = "membership_type_id is required"
	}
	if in.HomeBranchID <= 0 {
		errs["home_branch_id"] = "home_branch_id is required"
	}
	if strings.TrimSpace(in.CardNumber) == "" {
		errs["card_number"] = "card_number is required"
	}
	if strings.TrimSpace(in.FirstName) == "" {
		errs["first_name"] = "first_name is required"
	}
	if strings.TrimSpace(in.LastName) == "" {
		errs["last_name"] = "last_name is required"
	}
	if strings.TrimSpace(in.Email) == "" {
		errs["email"] = "email is required"
	} else if _, err := mail.ParseAddress(in.Email); err != nil {
		errs["email"] = "email must be a valid email address"
	}
	if strings.TrimSpace(in.Status) == "" {
		errs["status"] = "status is required"
	}
	if strings.TrimSpace(in.ExpiresAt) == "" {
		errs["expires_at"] = "expires_at is required (RFC3339)"
	} else if _, err := time.Parse(time.RFC3339, in.ExpiresAt); err != nil {
		errs["expires_at"] = "expires_at must be RFC3339 (example: 2026-12-31T00:00:00Z)"
	}

	if len(errs) == 0 {
		return nil
	}
	return errs
}

// PATCH (partial update) — pointers lets me detect "field omitted" vs "field provided"
type MemberPatch struct {
	MembershipTypeID *int64  `json:"membership_type_id"`
	HomeBranchID     *int64  `json:"home_branch_id"`
	CardNumber       *string `json:"card_number"`
	FirstName        *string `json:"first_name"`
	LastName         *string `json:"last_name"`
	Email            *string `json:"email"`
	Phone            *string `json:"phone"`
	Address          *string `json:"address"`
	Status           *string `json:"status"`
	ExpiresAt        *string `json:"expires_at"`
}

func (p MemberPatch) Validate() map[string]string {
	errs := map[string]string{}

	if p.MembershipTypeID != nil && *p.MembershipTypeID <= 0 {
		errs["membership_type_id"] = "must be > 0"
	}
	if p.HomeBranchID != nil && *p.HomeBranchID <= 0 {
		errs["home_branch_id"] = "must be > 0"
	}
	if p.CardNumber != nil && strings.TrimSpace(*p.CardNumber) == "" {
		errs["card_number"] = "cannot be empty"
	}
	if p.FirstName != nil && strings.TrimSpace(*p.FirstName) == "" {
		errs["first_name"] = "cannot be empty"
	}
	if p.LastName != nil && strings.TrimSpace(*p.LastName) == "" {
		errs["last_name"] = "cannot be empty"
	}
	if p.Email != nil {
		if strings.TrimSpace(*p.Email) == "" {
			errs["email"] = "cannot be empty"
		} else if _, err := mail.ParseAddress(*p.Email); err != nil {
			errs["email"] = "must be a valid email address"
		}
	}
	if p.Status != nil && strings.TrimSpace(*p.Status) == "" {
		errs["status"] = "cannot be empty"
	}
	if p.ExpiresAt != nil {
		if strings.TrimSpace(*p.ExpiresAt) == "" {
			errs["expires_at"] = "cannot be empty"
		} else if _, err := time.Parse(time.RFC3339, *p.ExpiresAt); err != nil {
			errs["expires_at"] = "must be RFC3339"
		}
	}

	if len(errs) == 0 {
		return nil
	}
	return errs
}
