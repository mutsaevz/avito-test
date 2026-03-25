-- Начальная схема БД: переговорки, расписания, материализованные слоты, брони.
-- Все моменты времени храним в TIMESTAMPTZ (UTC на уровне приложения).

CREATE TABLE IF NOT EXISTS rooms (
    id          UUID PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT,
    capacity    INTEGER,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS schedules (
    id           UUID PRIMARY KEY,
    room_id      UUID NOT NULL UNIQUE REFERENCES rooms(id) ON DELETE CASCADE,
    days_of_week INTEGER[] NOT NULL,
    start_time   TEXT NOT NULL,
    end_time     TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS slots (
    id         UUID PRIMARY KEY,
    room_id    UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    start_ts   TIMESTAMPTZ NOT NULL,
    end_ts     TIMESTAMPTZ NOT NULL,
    UNIQUE (room_id, start_ts)
);

CREATE INDEX IF NOT EXISTS idx_slots_room_start ON slots (room_id, start_ts);

CREATE TABLE IF NOT EXISTS bookings (
    id               UUID PRIMARY KEY,
    slot_id          UUID NOT NULL REFERENCES slots(id) ON DELETE CASCADE,
    user_id          UUID NOT NULL,
    status           TEXT NOT NULL CHECK (status IN ('active', 'cancelled')),
    conference_link  TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Только одна активная бронь на слот (требование предметной области).
CREATE UNIQUE INDEX IF NOT EXISTS bookings_one_active_per_slot
    ON bookings (slot_id)
    WHERE status = 'active';

CREATE INDEX IF NOT EXISTS idx_bookings_user ON bookings (user_id);
