package models

type Role string

const (
	RoleUser        Role = "user"
	RoleModerator   Role = "moderator"
	RoleEditor      Role = "editor"
	RoleCommentator Role = "commentator"
	RoleAdmin       Role = "admin"
)

type User struct {
	ID              int    `json:"id" bson:"_id,omitempty"`
	Email           string `json:"email" bson:"email"`
	DisplayName     string `json:"display_name" bson:"display_name"`
	Role            Role   `json:"role" bson:"role"`
	EmailVerified   bool   `json:"email_verified" bson:"email_verified"`
	HashedPassword  string `json:"-" bson:"hashed_password"` 
	VerificationKey string `json:"-" bson:"verification_key"` 
}

