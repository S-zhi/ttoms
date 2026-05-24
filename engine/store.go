package engine

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	types "btoms/kitex_gen/ttoms/types"

	_ "github.com/go-sql-driver/mysql"
)

type Store struct {
	db *sql.DB
}

func NewStore(dsn string) (*Store, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}
	s := &Store{db: db}
	if err := s.ExecuteSchema(); err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	return s, nil
}

func (s *Store) ExecuteSchema() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS projects (
			project_id   VARCHAR(128) NOT NULL PRIMARY KEY,
			title        VARCHAR(512) NOT NULL DEFAULT '',
			status       INT NOT NULL DEFAULT 0,
			prompt       TEXT,
			slots_json   LONGTEXT,
			created_at   BIGINT NOT NULL,
			completed_at BIGINT DEFAULT NULL,
			result_url   VARCHAR(1024) DEFAULT '',
			share_url    VARCHAR(1024) DEFAULT '',
			error_msg    TEXT,
			total_steps  INT DEFAULT 0,
			duration_ms  INT DEFAULT 0,
			credits      INT DEFAULT 0,
			archived     TINYINT DEFAULT 0,
			cur_version  VARCHAR(64) DEFAULT 'v1',
			owner_id     VARCHAR(128) DEFAULT ''
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`)
	if err != nil {
		return fmt.Errorf("create projects: %w", err)
	}

	_, err = s.db.Exec(`
		CREATE TABLE IF NOT EXISTS project_versions (
			version_id  VARCHAR(128) NOT NULL PRIMARY KEY,
			project_id  VARCHAR(36) NOT NULL,
			version_tag VARCHAR(64) NOT NULL DEFAULT 'v1',
			parent_ver  VARCHAR(64) DEFAULT NULL,
			status      INT NOT NULL DEFAULT 0,
			error_log   TEXT,
			token_usage INT NOT NULL DEFAULT 0,
			code_length INT NOT NULL DEFAULT 0,
			created_at  BIGINT NOT NULL DEFAULT 0,
			INDEX idx_pv_project (project_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`)
	if err != nil {
		return fmt.Errorf("create project_versions: %w", err)
	}

	_, err = s.db.Exec(`
		CREATE TABLE IF NOT EXISTS version_codes (
			version_id   VARCHAR(128) NOT NULL PRIMARY KEY,
			version_tag  VARCHAR(64) NOT NULL DEFAULT '',
			code_content LONGTEXT NOT NULL,
			created_at   BIGINT NOT NULL DEFAULT 0
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`)
	if err != nil {
		return fmt.Errorf("create version_codes: %w", err)
	}

	_, err = s.db.Exec(`
		CREATE TABLE IF NOT EXISTS conversations (
			session_id   VARCHAR(128) NOT NULL,
			project_id   VARCHAR(128) NOT NULL,
			role         VARCHAR(32) NOT NULL,
			content      LONGTEXT,
			slot_context TEXT,
			timestamp    BIGINT NOT NULL,
			INDEX idx_conv_project (project_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`)
	if err != nil {
		return fmt.Errorf("create conversations: %w", err)
	}

	_, err = s.db.Exec(`
		CREATE TABLE IF NOT EXISTS byok_config (
			id              INT NOT NULL DEFAULT 1 PRIMARY KEY,
			provider        VARCHAR(32) NOT NULL DEFAULT 'openai',
			api_key_masked  VARCHAR(128) DEFAULT NULL,
			base_url        VARCHAR(256) DEFAULT NULL,
			model_override  VARCHAR(64) DEFAULT NULL,
			enabled         TINYINT DEFAULT 0,
			updated_at      BIGINT DEFAULT NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`)
	if err != nil {
		return fmt.Errorf("create byok_config: %w", err)
	}

	return nil
}

func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) CreateProject(rec *ProjectRecord) error {
	slotsJSON, err := marshalSlots(rec.Slots)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(
		`INSERT INTO projects (project_id, title, status, prompt, slots_json, created_at, owner_id) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		rec.ProjectID, rec.Title, int32(rec.Status), rec.Prompt, slotsJSON, rec.CreatedAt, rec.OwnerID,
	)
	return err
}

func (s *Store) GetProject(projectID string) (*ProjectRecord, error) {
	row := s.db.QueryRow(
		`SELECT project_id, title, status, prompt, slots_json, created_at, completed_at,
		        error_msg, result_url, share_url, total_steps, duration_ms, credits, archived, cur_version, COALESCE(owner_id,'')
		 FROM projects WHERE project_id = ?`, projectID,
	)

	var rec ProjectRecord
	var status int32
	var slotsJSON sql.NullString
	var completedAt sql.NullInt64
	var errorMsg, resultURL, shareURL sql.NullString
	if err := row.Scan(
		&rec.ProjectID, &rec.Title, &status, &rec.Prompt, &slotsJSON,
		&rec.CreatedAt, &completedAt, &errorMsg, &resultURL, &shareURL,
		&rec.TotalSteps, &rec.DurationMs, &rec.Credits, &rec.Archived, &rec.CurVersion, &rec.OwnerID,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("project not found: %s", projectID)
		}
		return nil, err
	}
	rec.Status = types.ProjectStatus(status)
	if slotsJSON.Valid && slotsJSON.String != "" {
		rec.Slots = unmarshalSlots(slotsJSON.String)
	}
	if completedAt.Valid {
		rec.CompletedAt = &completedAt.Int64
	}
	rec.ErrorMsg = errorMsg.String
	rec.ResultURL = resultURL.String
	rec.ShareURL = shareURL.String
	return &rec, nil
}

func (s *Store) ListProjects(includeArchived bool, ownerID string, cursor string, limit int32) ([]*ProjectRecord, bool, *string, error) {
	baseQuery := `SELECT project_id, title, status, prompt, slots_json, created_at, completed_at,
		error_msg, result_url, share_url, total_steps, duration_ms, credits, archived, cur_version, COALESCE(owner_id,'')
		FROM projects WHERE 1=1`
	var args []interface{}

	if !includeArchived {
		baseQuery += " AND archived = 0"
	}
	if ownerID != "" {
		baseQuery += " AND owner_id = ?"
		args = append(args, ownerID)
	}
	if cursor != "" {
		var cursorCreatedAt int64
		row := s.db.QueryRow(`SELECT created_at FROM projects WHERE project_id = ?`, cursor)
		if err := row.Scan(&cursorCreatedAt); err != nil {
			if err == sql.ErrNoRows {
				return nil, false, nil, nil
			}
			return nil, false, nil, err
		}
		baseQuery += " AND created_at <= ?"
		args = append(args, cursorCreatedAt)
	}
	baseQuery += " ORDER BY created_at DESC LIMIT ?"
	args = append(args, limit+1)

	rows, err := s.db.Query(baseQuery, args...)
	if err != nil {
		return nil, false, nil, err
	}
	defer rows.Close()

	var records []*ProjectRecord
	for rows.Next() {
		var rec ProjectRecord
		var status int32
		var slotsJSON sql.NullString
		var completedAt sql.NullInt64
		var errorMsg, resultURL, shareURL sql.NullString
		if err := rows.Scan(
			&rec.ProjectID, &rec.Title, &status, &rec.Prompt, &slotsJSON,
			&rec.CreatedAt, &completedAt, &errorMsg, &resultURL, &shareURL,
			&rec.TotalSteps, &rec.DurationMs, &rec.Credits, &rec.Archived, &rec.CurVersion, &rec.OwnerID,
		); err != nil {
			return nil, false, nil, err
		}
		rec.Status = types.ProjectStatus(status)
		if slotsJSON.Valid && slotsJSON.String != "" {
			rec.Slots = unmarshalSlots(slotsJSON.String)
		}
		rec.ErrorMsg = errorMsg.String
		rec.ResultURL = resultURL.String
		rec.ShareURL = shareURL.String
		if completedAt.Valid {
			rec.CompletedAt = &completedAt.Int64
		}
		records = append(records, &rec)
	}

	hasMore := len(records) > int(limit)
	var nextCursor *string
	if hasMore {
		records = records[:limit]
		nc := records[len(records)-1].ProjectID
		nextCursor = &nc
	}

	return records, hasMore, nextCursor, nil
}

func (s *Store) UpdateProjectMeta(projectID string, title *string, archived *bool) error {
	var setClauses []string
	var args []interface{}
	if title != nil {
		setClauses = append(setClauses, "title = ?")
		args = append(args, *title)
	}
	if archived != nil {
		setClauses = append(setClauses, "archived = ?")
		args = append(args, *archived)
	}
	if len(setClauses) == 0 {
		return nil
	}
	query := "UPDATE projects SET " + setClauses[0]
	for i := 1; i < len(setClauses); i++ {
		query += ", " + setClauses[i]
	}
	query += " WHERE project_id = ?"
	args = append(args, projectID)
	result, err := s.db.Exec(query, args...)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return fmt.Errorf("project not found: %s", projectID)
	}
	return nil
}

func (s *Store) DeleteProject(projectID string) error {
	result, err := s.db.Exec(
		`UPDATE projects SET status = ? WHERE project_id = ?`,
		int32(types.ProjectStatus_CANCELLED), projectID,
	)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return fmt.Errorf("project not found: %s", projectID)
	}
	return nil
}

func (s *Store) UpdateProjectStatus(projectID string, status types.ProjectStatus, errorMsg string) error {
	var completedAt *int64
	if status == types.ProjectStatus_SUCCEEDED || status == types.ProjectStatus_FAILED {
		now := time.Now().Unix()
		completedAt = &now
	}
	_, err := s.db.Exec(
		`UPDATE projects SET status = ?, completed_at = ?, error_msg = ? WHERE project_id = ?`,
		int32(status), completedAt, errorMsg, projectID,
	)
	return err
}

func (s *Store) UpdateProjectStatusRunning(projectID string) error {
	_, err := s.db.Exec(
		`UPDATE projects SET status = ? WHERE project_id = ?`,
		int32(types.ProjectStatus_RUNNING), projectID,
	)
	return err
}

func (s *Store) UpdateSlots(projectID string, slots *types.ProjectSlots) error {
	slotsJSON, err := marshalSlots(slots)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`UPDATE projects SET slots_json = ? WHERE project_id = ?`, slotsJSON, projectID)
	return err
}

func (s *Store) UpdateCurVersion(projectID, curVersion string) error {
	_, err := s.db.Exec(`UPDATE projects SET cur_version = ? WHERE project_id = ?`, curVersion, projectID)
	return err
}

func (s *Store) ListVersions(projectID string) ([]*types.VersionEntry, string, error) {
	rows, err := s.db.Query(
		`SELECT version_id, version_tag, parent_ver, status, error_log, token_usage, code_length, created_at
		 FROM project_versions WHERE project_id = ? ORDER BY created_at ASC`, projectID,
	)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var versions []*types.VersionEntry
	var parentVer, errorLog sql.NullString
	for rows.Next() {
		var v types.VersionEntry
		var status int32
		if err := rows.Scan(
			&v.VersionId, &v.VersionTag, &parentVer, &status, &errorLog,
			&v.TokenUsage, &v.CodeLength, &v.CreatedAt,
		); err != nil {
			return nil, "", err
		}
		v.Status = types.VersionStatus(status)
		if parentVer.Valid {
			v.ParentVersion = &parentVer.String
		}
		if errorLog.Valid {
			v.ErrorLog = &errorLog.String
		}
		versions = append(versions, &v)
	}

	var curVersion string
	row := s.db.QueryRow(`SELECT cur_version FROM projects WHERE project_id = ?`, projectID)
	if err := row.Scan(&curVersion); err != nil && err != sql.ErrNoRows {
		return nil, "", err
	}
	if curVersion == "" {
		curVersion = "v1"
	}

	return versions, curVersion, nil
}

func (s *Store) GetVersionCode(versionID string) (*VersionCodeRecord, error) {
	row := s.db.QueryRow(
		`SELECT version_id, version_tag, code_content, created_at FROM version_codes WHERE version_id = ?`,
		versionID,
	)
	var rec VersionCodeRecord
	if err := row.Scan(&rec.VersionID, &rec.VersionTag, &rec.CodeContent, &rec.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("version not found: %s", versionID)
		}
		return nil, err
	}
	return &rec, nil
}

func (s *Store) GetTokenUsage() (totalTokens, projectCount int32, err error) {
	row := s.db.QueryRow(
		`SELECT COALESCE(SUM(credits), 0), COUNT(*) FROM projects WHERE archived = 0`,
	)
	err = row.Scan(&totalTokens, &projectCount)
	return
}

func (s *Store) SaveConversation(msg *types.SessionMessage) error {
	_, err := s.db.Exec(
		`INSERT INTO conversations (session_id, project_id, role, content, slot_context, timestamp) VALUES (?, ?, ?, ?, ?, ?)`,
		msg.GetSessionId(), msg.GetProjectId(), msg.GetRole(), msg.GetContent(), msg.GetSlotContext(), msg.GetTimestamp(),
	)
	return err
}

func (s *Store) ListConversations(projectID, cursor string, limit int32) ([]*types.SessionMessage, bool, *string, error) {
	if limit <= 0 {
		limit = 20
	}

	var rows *sql.Rows
	var err error
	if cursor == "" {
		rows, err = s.db.Query(
			`SELECT session_id, project_id, role, content, slot_context, timestamp
			 FROM conversations WHERE project_id = ?
			 ORDER BY timestamp ASC LIMIT ?`,
			projectID, limit+1,
		)
	} else {
		rows, err = s.db.Query(
			`SELECT session_id, project_id, role, content, slot_context, timestamp
			 FROM conversations WHERE project_id = ? AND timestamp > (SELECT timestamp FROM conversations WHERE session_id = ?)
			 ORDER BY timestamp ASC LIMIT ?`,
			projectID, cursor, limit+1,
		)
	}
	if err != nil {
		return nil, false, nil, err
	}
	defer rows.Close()

	var msgs []*types.SessionMessage
	var slotCtx sql.NullString
	for rows.Next() {
		var m types.SessionMessage
		if err := rows.Scan(&m.SessionId, &m.ProjectId, &m.Role, &m.Content, &slotCtx, &m.Timestamp); err != nil {
			return nil, false, nil, err
		}
		if slotCtx.Valid {
			m.SlotContext = &slotCtx.String
		}
		msgs = append(msgs, &m)
	}

	hasMore := len(msgs) > int(limit)
	var nextCursor *string
	if hasMore {
		msgs = msgs[:limit]
		nc := msgs[len(msgs)-1].GetSessionId()
		nextCursor = &nc
	}

	return msgs, hasMore, nextCursor, nil
}

func (s *Store) SaveVersionCode(versionID, tag, code string) error {
	now := time.Now().Unix()
	_, err := s.db.Exec(
		`INSERT INTO version_codes (version_id, version_tag, code_content, created_at) VALUES (?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE version_tag = VALUES(version_tag), code_content = VALUES(code_content), created_at = VALUES(created_at)`,
		versionID, tag, code, now,
	)
	if err != nil {
		return err
	}

	projectID := versionID
	if idx := strings.LastIndex(versionID, "_v"); idx > 0 {
		projectID = versionID[:idx]
	}
	_, err = s.db.Exec(
		`INSERT INTO project_versions (version_id, project_id, version_tag, status, created_at) VALUES (?, ?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE version_tag = VALUES(version_tag), status = VALUES(status)`,
		versionID, projectID, tag, 1, now,
	)
	return err
}

func (s *Store) UpdateVersionStatus(projectID string, status int) error {
	_, err := s.db.Exec(
		`UPDATE project_versions SET status = ? WHERE project_id = ? ORDER BY created_at DESC LIMIT 1`,
		status, projectID,
	)
	return err
}

func (s *Store) UpdateVersionStatusByID(versionID string, status int) error {
	_, err := s.db.Exec(
		`UPDATE project_versions SET status = ? WHERE version_id = ?`,
		status, versionID,
	)
	return err
}

func (s *Store) GetBYOKConfig() (*types.BYOKConfig, error) {
	row := s.db.QueryRow(
		`SELECT provider, api_key_masked, base_url, model_override, enabled, updated_at FROM byok_config WHERE id = 1`,
	)
	var cfg types.BYOKConfig
	var apiKeyMasked, baseURL, modelOverride sql.NullString
	var updatedAt sql.NullInt64
	if err := row.Scan(&cfg.Provider, &apiKeyMasked, &baseURL, &modelOverride, &cfg.Enabled, &updatedAt); err != nil {
		if err == sql.ErrNoRows {
			cfg.Provider = "openai"
			return &cfg, nil
		}
		return nil, err
	}
	if apiKeyMasked.Valid {
		cfg.ApiKeyMasked = &apiKeyMasked.String
	}
	if baseURL.Valid {
		cfg.BaseUrl = &baseURL.String
	}
	if modelOverride.Valid {
		cfg.ModelOverride = &modelOverride.String
	}
	if updatedAt.Valid {
		cfg.UpdatedAt = &updatedAt.Int64
	}
	return &cfg, nil
}

func (s *Store) SaveBYOKConfig(cfg *types.BYOKConfig) error {
	_, err := s.db.Exec(
		`INSERT INTO byok_config (id, provider, api_key_masked, base_url, model_override, enabled, updated_at)
		 VALUES (1, ?, ?, ?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE
		   provider = VALUES(provider), api_key_masked = VALUES(api_key_masked),
		   base_url = VALUES(base_url), model_override = VALUES(model_override),
		   enabled = VALUES(enabled), updated_at = VALUES(updated_at)`,
		cfg.Provider, cfg.ApiKeyMasked, cfg.BaseUrl, cfg.ModelOverride, cfg.Enabled, time.Now().Unix(),
	)
	return err
}

func marshalSlots(slots *types.ProjectSlots) (string, error) {
	if slots == nil {
		return "{}", nil
	}
	b, err := json.Marshal(slots)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func unmarshalSlots(jsonStr string) *types.ProjectSlots {
	var slots types.ProjectSlots
	if err := json.Unmarshal([]byte(jsonStr), &slots); err != nil {
		return &types.ProjectSlots{}
	}
	return &slots
}
