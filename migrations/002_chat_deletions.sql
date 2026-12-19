CREATE TABLE IF NOT EXISTS chat_deletions (
	chat_id int NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
	user_id int NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	last_message_id int NOT NULL DEFAULT 0,
	deleted_at timestamptz NOT NULL DEFAULT now(),
	PRIMARY KEY (chat_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_chat_deletions_user_id ON chat_deletions (user_id);
