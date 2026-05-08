CREATE TABLE IF NOT EXISTS subscriptions (
    id UUID PRIMARY KEY, -- id - UUID уникальный идентификатор подписки. Чем отличается от bigint? UUID - уникальный идентификатор, который генерируется автоматически. Bigint - уникальный идентификатор, который генерируется пользователем.
    service_name TEXT NOT NULL, -- service_name - название сервиса. TEXT - строка. NOT NULL - не может быть пустой.
    price INTEGER NOT NULL CHECK (price >= 0), -- price - цена подписки. INTEGER - целое число. NOT NULL - не может быть пустой. CHECK (price >= 0) - проверяет, что цена подписки больше или равна 0.
    user_id UUID NOT NULL, -- user_id - UUID уникальный идентификатор пользователя. UUID - уникальный идентификатор, который генерируется автоматически. NOT NULL - не может быть пустой.
    start_date DATE NOT NULL, -- start_date - дата начала подписки. DATE - дата. NOT NULL - не может быть пустой.
    end_date DATE NULL, -- end_date - дата окончания подписки. DATE - дата. NULL - может быть пустой.
    created_at TIMESTAMP NOT NULL, -- created_at - дата создания подписки. TIMESTAMP - дата и время. NOT NULL - не может быть пустой.
    updated_at TIMESTAMP NOT NULL, -- updated_at - дата обновления подписки. TIMESTAMP - дата и время. NOT NULL - не может быть пустой. 
    CONSTRAINT subscriptions_end_date_check CHECK (end_date IS NULL OR end_date >= start_date) -- CONSTRAINT subscriptions_end_date_check CHECK (end_date IS NULL OR end_date >= start_date) - проверяет, что дата окончания подписки больше или равна дате начала подписки.
);
