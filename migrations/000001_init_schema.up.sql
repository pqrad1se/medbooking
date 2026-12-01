CREATE TABLE IF NOT EXISTS users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    full_name     VARCHAR(150) NOT NULL,
    phone         VARCHAR(20),
    role          VARCHAR(20)  NOT NULL DEFAULT 'client'
                  CHECK (role IN ('client', 'specialist', 'admin')),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS specialists (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    specialization VARCHAR(100) NOT NULL,
    bio            TEXT,
    is_active      BOOLEAN NOT NULL DEFAULT true,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS procedures (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name         VARCHAR(150) NOT NULL UNIQUE,
    description  TEXT,
    duration_min INT NOT NULL CHECK (duration_min BETWEEN 15 AND 480),
    price        NUMERIC(10, 2) NOT NULL CHECK (price >= 0),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS specialist_procedures (
    specialist_id UUID NOT NULL REFERENCES specialists (id) ON DELETE CASCADE,
    procedure_id  UUID NOT NULL REFERENCES procedures (id) ON DELETE CASCADE,
    PRIMARY KEY (specialist_id, procedure_id)
);

CREATE TABLE IF NOT EXISTS work_schedules (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    specialist_id UUID NOT NULL REFERENCES specialists (id) ON DELETE CASCADE,
    weekday       SMALLINT NOT NULL CHECK (weekday BETWEEN 1 AND 7),
    start_time    TIME NOT NULL,
    end_time      TIME NOT NULL,
    CONSTRAINT chk_schedule_period CHECK (end_time > start_time),
    CONSTRAINT uq_schedule_day UNIQUE (specialist_id, weekday)
);

CREATE TABLE IF NOT EXISTS appointments (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id     UUID NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    specialist_id UUID NOT NULL REFERENCES specialists (id) ON DELETE RESTRICT,
    procedure_id  UUID NOT NULL REFERENCES procedures (id) ON DELETE RESTRICT,
    start_at      TIMESTAMPTZ NOT NULL,
    end_at        TIMESTAMPTZ NOT NULL,
    status        VARCHAR(20) NOT NULL DEFAULT 'scheduled'
                  CHECK (status IN ('scheduled', 'completed', 'cancelled')),
    comment       TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_appointment_period CHECK (end_at > start_at)
);

-- индексы на внешние ключи postgres сам не создаёт
CREATE INDEX IF NOT EXISTS idx_specialist_procedures_procedure ON specialist_procedures (procedure_id);
CREATE INDEX IF NOT EXISTS idx_appointments_specialist_start ON appointments (specialist_id, start_at);
CREATE INDEX IF NOT EXISTS idx_appointments_client_start ON appointments (client_id, start_at);
CREATE INDEX IF NOT EXISTS idx_appointments_procedure ON appointments (procedure_id);
