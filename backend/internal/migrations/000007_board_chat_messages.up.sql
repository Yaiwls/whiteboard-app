CREATE TABLE IF NOT EXISTS board_chat_messages (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    board_id    UUID NOT NULL REFERENCES boards(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content     TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_board_chat_board_id ON board_chat_messages(board_id);
CREATE INDEX idx_board_chat_created_at ON board_chat_messages(board_id, created_at);
