-- тестовые данные для ручной проверки API
INSERT INTO users (id, email, password_hash, full_name, phone, role) VALUES
    ('11111111-1111-1111-1111-111111111111', 'ivanov@mail.ru',  '-', 'Иванов Иван Петрович',    '+79780000001', 'client'),
    ('22222222-2222-2222-2222-222222222222', 'petrova@mail.ru', '-', 'Петрова Анна Сергеевна',  '+79780000002', 'specialist'),
    ('33333333-3333-3333-3333-333333333333', 'sidorov@mail.ru', '-', 'Сидоров Олег Викторович', '+79780000003', 'specialist')
ON CONFLICT DO NOTHING;

INSERT INTO specialists (id, user_id, specialization, bio) VALUES
    ('aaaaaaaa-0000-0000-0000-000000000001', '22222222-2222-2222-2222-222222222222', 'Терапевт', 'Стаж 12 лет'),
    ('aaaaaaaa-0000-0000-0000-000000000002', '33333333-3333-3333-3333-333333333333', 'Стоматолог', 'Стаж 8 лет')
ON CONFLICT DO NOTHING;

INSERT INTO procedures (id, name, description, duration_min, price) VALUES
    ('bbbbbbbb-0000-0000-0000-000000000001', 'Консультация терапевта', 'Первичный приём', 30, 1500.00),
    ('bbbbbbbb-0000-0000-0000-000000000002', 'Лечение кариеса', NULL, 60, 4500.00),
    ('bbbbbbbb-0000-0000-0000-000000000003', 'Профессиональная чистка зубов', NULL, 45, 3000.00)
ON CONFLICT DO NOTHING;

INSERT INTO specialist_procedures (specialist_id, procedure_id) VALUES
    ('aaaaaaaa-0000-0000-0000-000000000001', 'bbbbbbbb-0000-0000-0000-000000000001'),
    ('aaaaaaaa-0000-0000-0000-000000000002', 'bbbbbbbb-0000-0000-0000-000000000002'),
    ('aaaaaaaa-0000-0000-0000-000000000002', 'bbbbbbbb-0000-0000-0000-000000000003')
ON CONFLICT DO NOTHING;

INSERT INTO work_schedules (specialist_id, weekday, start_time, end_time)
SELECT s.id, d, '09:00', '18:00'
FROM specialists s, generate_series(1, 5) AS d
WHERE s.id IN ('aaaaaaaa-0000-0000-0000-000000000001', 'aaaaaaaa-0000-0000-0000-000000000002')
ON CONFLICT DO NOTHING;
