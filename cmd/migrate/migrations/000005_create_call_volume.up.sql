CREATE TABLE call_volume_daily (
    caller_phone TEXT NOT NULL,
    call_date DATE NOT NULL,
    call_count INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (caller_phone, call_date)
);