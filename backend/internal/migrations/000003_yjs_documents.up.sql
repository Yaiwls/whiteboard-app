CREATE TABLE IF NOT EXISTS yjs_documents (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    board_id    VARCHAR(255) NOT NULL UNIQUE,
    state       BYTEA NOT NULL DEFAULT '',
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_yjs_documents_board_id ON yjs_documents(board_id);
