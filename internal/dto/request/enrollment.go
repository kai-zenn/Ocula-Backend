package request

import "time"

type JoinLearningSpaceRequest struct {
	Code string `json:"code" binding:"required,max=64"`
}

type CreateConsentRequest struct {
	LearnerAccountID             string    `json:"learner_account_id"`
	ConsentType                  string    `json:"consent_type"`
	PolicyVersion                string    `json:"policy_version"`
	ConsentingPersonName         string    `json:"consenting_person_name"`
	ConsentingPersonRelationship string    `json:"consenting_person_relationship"`
	ConsentMethod                string    `json:"consent_method"`
	EvidenceReference            *string   `json:"evidence_reference,omitempty"`
	GrantedAt                    time.Time `json:"granted_at"`
}

type RevokeConsentRequest struct {
	RevokedAt time.Time `json:"revoked_at"`
}
