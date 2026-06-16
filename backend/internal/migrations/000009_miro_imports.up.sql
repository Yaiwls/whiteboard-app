CREATE TABLE IF NOT EXISTS miro_imports (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    board_id    UUID NOT NULL REFERENCES boards(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users(id),
    source      VARCHAR(20) NOT NULL,
    miro_board_id   VARCHAR(255),
    miro_board_name VARCHAR(255),
    items_total     INTEGER NOT NULL DEFAULT 0,
    items_imported  INTEGER NOT NULL DEFAULT 0,
    status      VARCHAR(20) NOT NULL DEFAULT 'pending',
    error       TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_miro_imports_board_id ON miro_imports(board_id);
CREATE INDEX idx_miro_imports_user_id ON miro_imports(user_id);
