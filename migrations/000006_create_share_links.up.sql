CREATE TABLE IF NOT EXISTS share_links (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    set_id           UUID         NOT NULL,
    owner_learner_id UUID         NOT NULL,
    token_hash       VARCHAR(255) NOT NULL,
    status           VARCHAR(10)  NOT NULL DEFAULT 'active',
    revoked_at       TIMESTAMPTZ,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT share_links_pkey          PRIMARY KEY (id),
    CONSTRAINT share_links_token_hash_uq UNIQUE (token_hash),
    CONSTRAINT share_links_set_fk        FOREIGN KEY (set_id)           REFERENCES sets(id),
    CONSTRAINT share_links_owner_fk      FOREIGN KEY (owner_learner_id) REFERENCES learners(id)
);

CREATE INDEX IF NOT EXISTS idx_share_links_set_id           ON share_links(set_id);
CREATE INDEX IF NOT EXISTS idx_share_links_owner_learner_id ON share_links(owner_learner_id);
