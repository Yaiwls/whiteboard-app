CREATE TABLE IF NOT EXISTS board_share_links (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    board_id    UUID NOT NULL REFERENCES boards(id) ON DELETE CASCADE,
    token       VARCHAR(255) NOT NULL UNIQUE,
    permission  VARCHAR(20) NOT NULL DEFAULT 'viewer',
    password    VARCHAR(255),
    expires_at  TIMESTAMPTZ,
    created_by  UUID NOT NULL REFERENCES users(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_board_share_links_board_id ON board_share_links(board_id);
CREATE INDEX idx_board_share_links_token ON board_share_links(token);
