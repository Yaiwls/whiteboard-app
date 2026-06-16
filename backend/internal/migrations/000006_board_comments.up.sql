CREATE TABLE IF NOT EXISTS board_comments (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    board_id    UUID NOT NULL REFERENCES boards(id) ON DELETE CASCADE,
    shape_id    VARCHAR(255) NOT NULL,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    parent_id   UUID REFERENCES board_comments(id) ON DELETE CASCADE,
    content     TEXT NOT NULL,
    resolved    BOOLEAN NOT NULL DEFAULT false,
    position_x  DOUBLE PRECISION,
    position_y  DOUBLE PRECISION,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_board_comments_board_id ON board_comments(board_id);
CREATE INDEX idx_board_comments_shape_id ON board_comments(shape_id);
CREATE INDEX idx_board_comments_parent_id ON board_comments(parent_id) WHERE parent_id IS NOT NULL;
