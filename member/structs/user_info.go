package structs

import "time"

type UserInfo struct {
	Id                       int64
	CognitoId                *string
	HashId                   string
	Email                    string
	AccountName              *string
	ProfilePicturePath       string
	IsAdult                  bool
	IsMailMagazineSubscribed bool
	LastLoginAt              *time.Time
	RegisteredBy             *string
	CreatedBy                *int64
	CreatedAt                time.Time
	UpdatedBy                *int64
	UpdatedAt                time.Time
	DeletedBy                *int64
	DeletedAt                *time.Time
	PasswordUpdatedAt        *time.Time
	DeletionReason           *string
	Status                   string
	IsFirstLogin             *bool
	AdultAgreementAt         *time.Time
	WithdrawalReasonId       *int64
	PasswordHash             *string
}
