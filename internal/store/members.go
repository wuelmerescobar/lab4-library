package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/wuelmerescobar/lab4-library/internal/models"
)

var ErrNotFound = errors.New("not found")

type MemberStore struct {
	DB *sql.DB
}

func (s MemberStore) Insert(ctx context.Context, in models.MemberInput) (models.Member, error) {
	const q = `
		INSERT INTO members (
			membership_type_id, home_branch_id, card_number,
			first_name, last_name, email, phone, address,
			status, expires_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7,''),NULLIF($8,''),$9,$10)
		RETURNING member_id, membership_type_id, home_branch_id, card_number,
		          first_name, last_name, email, phone, address, status, joined_at, expires_at;
	`

	expiresAt, _ := time.Parse(time.RFC3339, in.ExpiresAt)

	var m models.Member
	err := s.DB.QueryRowContext(ctx, q,
		in.MembershipTypeID, in.HomeBranchID, in.CardNumber,
		in.FirstName, in.LastName, in.Email, in.Phone, in.Address,
		in.Status, expiresAt,
	).Scan(
		&m.MemberID, &m.MembershipTypeID, &m.HomeBranchID, &m.CardNumber,
		&m.FirstName, &m.LastName, &m.Email, &m.Phone, &m.Address,
		&m.Status, &m.JoinedAt, &m.ExpiresAt,
	)
	if err != nil {
		return models.Member{}, err
	}
	return m, nil
}

func (s MemberStore) Get(ctx context.Context, id int64) (models.Member, error) {
	const q = `
		SELECT member_id, membership_type_id, home_branch_id, card_number,
		       first_name, last_name, email, phone, address,
		       status, joined_at, expires_at
		FROM members
		WHERE member_id = $1;
	`

	var m models.Member
	err := s.DB.QueryRowContext(ctx, q, id).Scan(
		&m.MemberID, &m.MembershipTypeID, &m.HomeBranchID, &m.CardNumber,
		&m.FirstName, &m.LastName, &m.Email, &m.Phone, &m.Address,
		&m.Status, &m.JoinedAt, &m.ExpiresAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return models.Member{}, ErrNotFound
	}
	if err != nil {
		return models.Member{}, err
	}
	return m, nil
}

func (s MemberStore) GetAll(ctx context.Context) ([]models.Member, error) {
	const q = `
		SELECT member_id, membership_type_id, home_branch_id, card_number,
		       first_name, last_name, email, phone, address,
		       status, joined_at, expires_at
		FROM members
		ORDER BY member_id ASC;
	`

	rows, err := s.DB.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Member
	for rows.Next() {
		var m models.Member
		if err := rows.Scan(
			&m.MemberID, &m.MembershipTypeID, &m.HomeBranchID, &m.CardNumber,
			&m.FirstName, &m.LastName, &m.Email, &m.Phone, &m.Address,
			&m.Status, &m.JoinedAt, &m.ExpiresAt,
		); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s MemberStore) Delete(ctx context.Context, id int64) error {
	const q = `DELETE FROM members WHERE member_id = $1;`
	res, err := s.DB.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// PUT (full update)
func (s MemberStore) Update(ctx context.Context, id int64, in models.MemberInput) (models.Member, error) {
	const q = `
		UPDATE members
		SET membership_type_id=$1,
		    home_branch_id=$2,
		    card_number=$3,
		    first_name=$4,
		    last_name=$5,
		    email=$6,
		    phone=NULLIF($7,''),
		    address=NULLIF($8,''),
		    status=$9,
		    expires_at=$10
		WHERE member_id=$11
		RETURNING member_id, membership_type_id, home_branch_id, card_number,
		          first_name, last_name, email, phone, address,
		          status, joined_at, expires_at;
	`

	expiresAt, _ := time.Parse(time.RFC3339, in.ExpiresAt)

	var m models.Member
	err := s.DB.QueryRowContext(ctx, q,
		in.MembershipTypeID, in.HomeBranchID, in.CardNumber,
		in.FirstName, in.LastName, in.Email,
		in.Phone, in.Address, in.Status, expiresAt, id,
	).Scan(
		&m.MemberID, &m.MembershipTypeID, &m.HomeBranchID, &m.CardNumber,
		&m.FirstName, &m.LastName, &m.Email, &m.Phone, &m.Address,
		&m.Status, &m.JoinedAt, &m.ExpiresAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return models.Member{}, ErrNotFound
	}
	if err != nil {
		return models.Member{}, err
	}
	return m, nil
}

// PATCH (partial update using pointers)
func (s MemberStore) Patch(ctx context.Context, id int64, p models.MemberPatch) (models.Member, error) {
	current, err := s.Get(ctx, id)
	if err != nil {
		return models.Member{}, err
	}

	// Start with current values
	in := models.MemberInput{
		MembershipTypeID: current.MembershipTypeID,
		HomeBranchID:     current.HomeBranchID,
		CardNumber:       current.CardNumber,
		FirstName:        current.FirstName,
		LastName:         current.LastName,
		Email:            current.Email,
		Status:           current.Status,
		ExpiresAt:        current.ExpiresAt.Format(time.RFC3339),
	}
	if current.Phone != nil {
		in.Phone = *current.Phone
	}
	if current.Address != nil {
		in.Address = *current.Address
	}

	// Apply patch only where non-nil
	if p.MembershipTypeID != nil {
		in.MembershipTypeID = *p.MembershipTypeID
	}
	if p.HomeBranchID != nil {
		in.HomeBranchID = *p.HomeBranchID
	}
	if p.CardNumber != nil {
		in.CardNumber = *p.CardNumber
	}
	if p.FirstName != nil {
		in.FirstName = *p.FirstName
	}
	if p.LastName != nil {
		in.LastName = *p.LastName
	}
	if p.Email != nil {
		in.Email = *p.Email
	}
	if p.Phone != nil {
		in.Phone = *p.Phone
	}
	if p.Address != nil {
		in.Address = *p.Address
	}
	if p.Status != nil {
		in.Status = *p.Status
	}
	if p.ExpiresAt != nil {
		in.ExpiresAt = *p.ExpiresAt
	}

	return s.Update(ctx, id, in)
}
