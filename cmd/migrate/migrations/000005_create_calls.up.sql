CREATE TABLE calls (
    id UUID PRIMARY KEY,
    caller_phone TEXT NOT NULL,
    recipient_user_id UUID NOT NULL,
    call_time TIMESTAMPTZ(6) NOT NULL
);