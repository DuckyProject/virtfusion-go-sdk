package types

// User 表示用户的核心字段（用于列表/详情等常见场景）。
type User struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Email         string `json:"email"`
	ExtRelationID int    `json:"extRelationId"`
}

// UserWithPassword 表示创建/重置等场景可能返回的密码字段。
type UserWithPassword struct {
	User
	Password string `json:"password,omitempty"`
}

type AuthenticationToken struct {
	Token     string `json:"token"`
	Name      string `json:"name"`
	ExpiresAt string `json:"expires_at,omitempty"`
}

type PasswordReset struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
