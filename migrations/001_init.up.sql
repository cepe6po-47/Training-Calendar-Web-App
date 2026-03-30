CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'employee'))
);

CREATE TABLE trainings (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    trainer_name TEXT NOT NULL,
    date_time TIMESTAMP WITH TIME ZONE NOT NULL,
    capacity INTEGER NOT NULL CHECK (capacity > 0),
    status TEXT NOT NULL DEFAULT 'planned' CHECK (status IN ('planned', 'completed', 'canceled')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE training_enrollments (
    id SERIAL PRIMARY KEY,
    training_id INTEGER REFERENCES trainings(id) ON DELETE CASCADE,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'canceled')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(training_id, user_id)
);

-- Индексы по ТЗ
CREATE INDEX idx_trainings_status_date ON trainings(status, date_time);
CREATE UNIQUE INDEX idx_enrollments_training_user ON training_enrollments(training_id, user_id);
CREATE INDEX idx_enrollments_user_status ON training_enrollments(user_id, status);

-- Добавляем двух пользователей
INSERT INTO users (name, role) VALUES
    ('Иван Иванов', 'admin'),
    ('Пётр Петров', 'employee');