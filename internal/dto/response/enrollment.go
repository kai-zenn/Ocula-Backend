package response

import (
	"time"

	"github.com/google/uuid"
)

type EnrollmentResponse struct {
	ID               uuid.UUID  `json:"id"`
	LearningSpaceID  uuid.UUID  `json:"learning_space_id"`
	StudentAccountID uuid.UUID  `json:"student_account_id"`
	JoinCodeID       uuid.UUID  `json:"join_code_id"`
	Status           string     `json:"status"`
	JoinedAt         time.Time  `json:"joined_at"`
	EndedAt          *time.Time `json:"ended_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
} 

type LearningSpaceStudentResponse struct {
	Enrollment EnrollmentResponse `json:"enrollment"`
	Student    AccountResponse    `json:"student"`
}

type ConsentResponse struct {
	ID                           uuid.UUID  `json:"id"`
	LearnerAccountID             uuid.UUID  `json:"learner_account_id"`
	ConsentType                  string     `json:"consent_type"`
	PolicyVersion                string     `json:"policy_version"`
	ConsentingPersonName         string     `json:"consenting_person_name"`
	ConsentingPersonRelationship string     `json:"consenting_person_relationship"`
	ConsentMethod                string     `json:"consent_method"`
	EvidenceReference            *string    `json:"evidence_reference,omitempty"`
	GrantedAt                    time.Time  `json:"granted_at"`
	RevokedAt                    *time.Time `json:"revoked_at,omitempty"`
	CreatedAt                    time.Time  `json:"created_at"`
}
