CREATE TABLE IF NOT EXISTS review_marks (
    id         UUID        NOT NULL,
    learner_id UUID        NOT NULL,
    card_id    UUID        NOT NULL,
    known      BOOLEAN     NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT review_marks_pkey       PRIMARY KEY (id),
    CONSTRAINT review_marks_learner_fk FOREIGN KEY (learner_id) REFERENCES learners(id),
    CONSTRAINT review_marks_card_fk    FOREIGN KEY (card_id)    REFERENCES cards(id)
);

CREATE INDEX IF NOT EXISTS idx_review_marks_learner_card ON review_marks(learner_id, card_id);
CREATE INDEX IF NOT EXISTS idx_review_marks_card_id      ON review_marks(card_id);
