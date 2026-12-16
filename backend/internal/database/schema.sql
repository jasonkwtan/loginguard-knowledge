CREATE TABLE IF NOT EXISTS public.runbooks (
    id UUID PRIMARY KEY,
    title TEXT NOT NULL CHECK (length(btrim(title)) > 0)
);

CREATE TABLE IF NOT EXISTS public.runbook_revisions (
    runbook_id UUID NOT NULL REFERENCES public.runbooks (id) ON DELETE CASCADE,
    revision INTEGER NOT NULL CHECK (revision > 0),
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (runbook_id, revision)
);
