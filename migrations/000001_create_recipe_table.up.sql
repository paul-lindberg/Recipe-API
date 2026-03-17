CREATE TABLE IF NOT EXISTS recipes (
    id bigserial NOT NULL,
    "name" varchar(50) NOT NULL,
    description text NULL,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT newtable_pk PRIMARY KEY (id)
);
