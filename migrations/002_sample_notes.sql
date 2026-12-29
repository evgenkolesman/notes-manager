-- Sample notes for a local run. The IDs are fixed, so that requests.http can name them.
INSERT INTO notes (id, title, content, format)
VALUES ('01900000-0000-7000-8000-000000000001', 'покупки', 'хлеб, молоко, кофе', 'text'),
       ('01900000-0000-7000-8000-000000000002', 'идеи для Rust', 'прокси перед LLM; очередь задач', 'text'),
       ('01900000-0000-7000-8000-000000000003', 'настройки', '{"theme": "dark", "fontSize": 14}', 'json'),
       ('01900000-0000-7000-8000-000000000004', 'встреча', 'в пятницу в 11:00 показать агента', 'text')
ON CONFLICT (id) DO NOTHING; -- safe to run by hand a second time
