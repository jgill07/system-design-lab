-- Schema of the shortener at lesson 01.
-- Postgres runs this file only one time, when the data folder is empty.

CREATE TABLE links (
    -- Internal key. Users never see it; the public key is "code".
    -- Identity column, not serial: the PostgreSQL docs recommend it for new
    -- applications. One counter in one database is enough for now; lesson 07
    -- (ID generation) and lesson 15 (sharding) come back to this choice.
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    -- UNIQUE creates a B-tree index on "code". The redirect uses that index,
    -- so we do not need another one.
    code text NOT NULL UNIQUE,

    url text NOT NULL,

    -- timestamptz stores one exact moment (in UTC). Plain "timestamp" does
    -- not know its time zone.
    created_at timestamptz NOT NULL DEFAULT now(),

    -- text has no length limit and is as fast as varchar(n), so the limits
    -- are CHECK constraints: they have a name and are easy to change later.
    CONSTRAINT links_code_length CHECK (char_length(code) BETWEEN 1 AND 32),
    CONSTRAINT links_url_length CHECK (char_length(url) BETWEEN 1 AND 2048)
);
