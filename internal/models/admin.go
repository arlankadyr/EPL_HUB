package models

type AdminStats struct {
	UsersCount        int64 `json:"users_count"`
	MatchesCount      int64 `json:"matches_count"`
	PlayersCount      int64 `json:"players_count"`
	NewsCount         int64 `json:"news_count"`
	RoleAdminCount    int64 `json:"role_admin_count"`
	RoleEditorCount   int64 `json:"role_editor_count"`
	RoleModeratorCount int64 `json:"role_moderator_count"`
	RoleCommentatorCount int64 `json:"role_commentator_count"`
	RoleUserCount     int64 `json:"role_user_count"`
}
