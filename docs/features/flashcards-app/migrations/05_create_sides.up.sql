CREATE TABLE IF NOT EXISTS sides (
    id         UUID        NOT NULL,
    card_id    UUID        NOT NULL,
    position   SMALLINT    NOT NULL,
    content    TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT sides_pkey              PRIMARY KEY (id),
    CONSTRAINT sides_card_fk           FOREIGN KEY (card_id) REFERENCES cards(id),
    CONSTRAINT sides_card_position_uq  UNIQUE (card_id, position)
);
