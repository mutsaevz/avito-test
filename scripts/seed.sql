-- Demo data for local runs. Safe to re-run (idempotent).
INSERT INTO rooms (id, name, description, capacity, created_at)
VALUES
  ('11111111-1111-4111-8111-111111111101'::uuid, 'Переговорка Алмаз', 'Демо-данные', 8, NOW()),
  ('11111111-1111-4111-8111-111111111102'::uuid, 'Переговорка Рубин', NULL, 4, NOW())
ON CONFLICT (id) DO NOTHING;

INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
VALUES
  (
    '22222222-2222-4222-8222-222222222201'::uuid,
    '11111111-1111-4111-8111-111111111101'::uuid,
    ARRAY[1, 2, 3, 4, 5, 6, 7],
    '09:00',
    '18:00'
  ),
  (
    '22222222-2222-4222-8222-222222222202'::uuid,
    '11111111-1111-4111-8111-111111111102'::uuid,
    ARRAY[1, 2, 3, 4, 5],
    '10:00',
    '19:00'
  )
ON CONFLICT (room_id) DO NOTHING;
