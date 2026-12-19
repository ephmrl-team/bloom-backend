CREATE TABLE IF NOT EXISTS message_deletions (
	id serial PRIMARY KEY,
	chat_id int NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
	message_id int NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
	user_id int NOT NULL DEFAULT 0,
	deleted_at timestamptz NOT NULL DEFAULT now(),
	UNIQUE (message_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_message_deletions_chat_id_id ON message_deletions (chat_id, id);
