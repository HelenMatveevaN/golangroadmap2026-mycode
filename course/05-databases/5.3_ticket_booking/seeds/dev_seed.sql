-- 1. Тестовые счета пользователей (баланс в копейках)
INSERT INTO public.accounts (user_id, balance, currency)
VALUES 
    -- Пользователь №1: "богатый" (10 000.00 руб.) — для проверки успешной покупки
    (1, 1000000, 'RUB'),
    -- Пользователь №2: "без денег" (0.00 руб.) — для проверки ошибки нехватки баланса (CHECK balance >= 0)
    (2, 0, 'RUB')
ON CONFLICT (user_id) DO UPDATE 
SET balance = EXCLUDED.balance, updated_at = now();

-- 2. Тестовые мероприятия (стоимость в копейках)
INSERT INTO public.events (id, name, cost, cnt_available)
OVERRIDING SYSTEM VALUE
VALUES 
    -- Мероприятие №1: есть билеты (цена 1 500.00 руб., доступно 5 мест)
    (1, 'Go Meetup Moscow', 150000, 5),
    -- Мероприятие №2: солд-аут (цена 2 000.00 руб., 0 мест) — для проверки ошибки нехватки мест (CHECK cnt_available >= 0)
    (2, 'Sold Out Rock Concert', 200000, 0)
ON CONFLICT (id) DO UPDATE 
SET name = EXCLUDED.name, cost = EXCLUDED.cost, cnt_available = EXCLUDED.cnt_available;

-- Синхронизируем счетчик автоинкремента (sequence) для events после явной вставки id = 1 и 2
SELECT setval(pg_get_serial_sequence('public.events', 'id'), COALESCE(MAX(id), 1)) FROM public.events;
