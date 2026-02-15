CREATE DATABASE latte;
CREATE TYPE order_status AS ENUM ('open', 'closed', 'canceled', 'accepted', 'rejected');




CREATE TABLE inventory (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50),
    quantity INTEGER,
    unit VARCHAR(50),
    last_updated TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
ALTER TABLE inventory ADD CONSTRAINT check_positive_inventory CHECK (quantity >= 0);

CREATE TABLE menu_items (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50),
    description VARCHAR(150),
    price DECIMAL,
    category VARCHAR(50),
    tags TEXT[],
    is_available BOOLEAN
);

CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    customer_name VARCHAR(50),
    status order_status,
    total_amount DECIMAL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    menu_item_id INTEGER REFERENCES menu_items(id),
    quantity INTEGER,
    price_at_order DECIMAL,
    customization JSONB,
    order_id INTEGER REFERENCES orders(id)
);

CREATE TABLE menu_item_ingredients (
    id SERIAL PRIMARY KEY,
    inventory_id INTEGER REFERENCES inventory(id),
    quantity_required INTEGER,
    menu_item_id INTEGER REFERENCES menu_items(id)
);

CREATE TABLE order_status_history (
    id SERIAL PRIMARY KEY,
    order_id INTEGER REFERENCES orders(id) ON DELETE CASCADE,
    old_status order_status,
    new_status order_status,
    changed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE price_history (
    id SERIAL PRIMARY KEY,
    menu_item_id INTEGER REFERENCES menu_items(id),
    old_price DECIMAL,
    new_price DECIMAL,
    changed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE inventory_transactions (
    id SERIAL PRIMARY KEY,
    quantity FLOAT,
    reason VARCHAR(70),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    inventory_id INTEGER REFERENCES inventory(id)
);

CREATE INDEX idx_menu_items_name ON menu_items(name);
CREATE INDEX idx_menu_items_category ON menu_items(category);
CREATE INDEX idx_menu_description ON menu_items USING gin(to_tsvector('english', description));
CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_orders_customer ON orders(customer_name);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_inventory_name ON inventory(name);
CREATE INDEX idx_menu_fts ON menu_items USING gin(to_tsvector('english', name || ' ' || description));



TRUNCATE TABLE inventory RESTART IDENTITY CASCADE;

INSERT INTO inventory (name, quantity, unit, last_updated)
VALUES 
    ('Espresso Beans', 15000, 'g', NOW()),     -- 1
    ('Decaf Beans', 5000, 'g', NOW()),         -- 2
    ('Whole Milk', 20000, 'ml', NOW()),        -- 3
    ('Oat Milk', 10000, 'ml', NOW()),          -- 4
    ('Almond Milk', 5000, 'ml', NOW()),        -- 5
    ('Heavy Cream', 2000, 'ml', NOW()),        -- 6
    ('White Sugar', 5000, 'g', NOW()),         -- 7
    ('Brown Sugar', 3000, 'g', NOW()),         -- 8
    ('Vanilla Syrup', 4000, 'ml', NOW()),      -- 9
    ('Caramel Syrup', 4000, 'ml', NOW()),      -- 10
    ('Hazelnut Syrup', 3000, 'ml', NOW()),     -- 11
    ('Chocolate Sauce', 5000, 'ml', NOW()),    -- 12
    ('Paper Cup (S)', 500, 'pcs', NOW()),      -- 13
    ('Paper Cup (M)', 500, 'pcs', NOW()),      -- 14
    ('Paper Cup (L)', 500, 'pcs', NOW()),      -- 15
    ('Plastic Lid', 1500, 'pcs', NOW()),       -- 16
    ('Green Tea Bags', 200, 'pcs', NOW()),     -- 17
    ('Black Tea Bags', 200, 'pcs', NOW()),     -- 18
    ('Matcha Powder', 1000, 'g', NOW()),       -- 19
    ('Flour', 10000, 'g', NOW()),              -- 20
    ('Butter', 2000, 'g', NOW()),              -- 21
    ('Eggs', 100, 'pcs', NOW());               -- 22



TRUNCATE TABLE menu_items RESTART IDENTITY CASCADE;

INSERT INTO menu_items (name, description, price, category, tags, is_available) VALUES
('Espresso', 'Rich and bold single shot coffee', 3.00, 'Coffee', ARRAY['hot', 'strong', 'caffeine'], true),
('Double Espresso', 'Double shot of rich coffee', 4.50, 'Coffee', ARRAY['hot', 'strong', 'caffeine'], true),
('Cappuccino', 'Espresso with steamed milk foam', 5.00, 'Coffee', ARRAY['hot', 'milk', 'classic'], true),
('Latte', 'Espresso with steamed milk', 5.50, 'Coffee', ARRAY['hot', 'milk', 'mild'], true),
('Vanilla Oat Latte', 'Latte with oat milk and vanilla', 6.50, 'Coffee', ARRAY['hot', 'vegan', 'sweet'], true),
('Caramel Macchiato', 'Espresso, vanilla, milk and caramel drizzle', 6.00, 'Coffee', ARRAY['hot', 'sweet', 'milk'], true),
('Iced Americano', 'Espresso shots topped with cold water and ice', 4.00, 'Coffee', ARRAY['cold', 'strong', 'sugar-free'], true),
('Green Tea', 'Organic Japanese Sencha', 3.50, 'Tea', ARRAY['hot', 'healthy', 'light'], true),
('Matcha Latte', 'Premium matcha green tea with steamed milk', 6.00, 'Tea', ARRAY['hot', 'antioxidant', 'green'], true),
('Hot Chocolate', 'Rich cocoa with steamed milk', 5.00, 'Beverage', ARRAY['hot', 'sweet', 'kids'], true),
('Croissant', 'Buttery flaky pastry', 3.50, 'Bakery', ARRAY['food', 'snack', 'french'], true),
('Chocolate Muffin', 'Double chocolate moist muffin', 4.00, 'Bakery', ARRAY['food', 'sweet', 'chocolate'], true);

INSERT INTO menu_item_ingredients (menu_item_id, inventory_id, quantity_required)
VALUES
    (1, 1, 18), (1, 13, 1), -- Espresso: Beans + Cup S
    (3, 1, 18), (3, 3, 150), (3, 14, 1), (3, 16, 1), -- Cappuccino
    (4, 1, 18), (4, 3, 200), (4, 14, 1), (4, 16, 1), -- Latte
    (5, 1, 18), (5, 4, 200), (5, 9, 20), (5, 14, 1), -- Vanilla Oat Latte
    (11, 20, 50), (11, 21, 20), -- Croissant: Flour + Butter (условно)
    (12, 20, 40), (12, 7, 20), (12, 12, 10); -- Muffin


INSERT INTO price_history (menu_item_id, old_price, new_price, changed_at) 
VALUES
    (1, 2.50, 3.00, NOW() - INTERVAL '3 months'),
    (4, 5.00, 5.50, NOW() - INTERVAL '1 month'),
    (11, 3.00, 3.50, NOW() - INTERVAL '2 weeks'),
    (5, 6.00, 6.50, NOW() - INTERVAL '5 days');


INSERT INTO inventory_transactions (inventory_id, quantity, reason, created_at) VALUES
(1, 5000, 'Monthly Restock', NOW() - INTERVAL '1 month'),
(3, 10000, 'Weekly Delivery', NOW() - INTERVAL '7 days'),
(13, 500, 'Restock Cups', NOW() - INTERVAL '2 days'),
(1, -100, 'Spilled beans accident', NOW() - INTERVAL '3 days');


TRUNCATE TABLE orders RESTART IDENTITY CASCADE;

-- Январь (Старые заказы) - CLOSED
INSERT INTO orders (customer_name, status, total_amount, created_at) VALUES
('John Doe', 'closed', 8.50, NOW() - INTERVAL '2 months'),
('Jane Smith', 'closed', 3.00, NOW() - INTERVAL '2 months' + INTERVAL '1 hour'),
('Bob Wilson', 'closed', 12.00, NOW() - INTERVAL '2 months' + INTERVAL '2 days'),
('Alice Cooper', 'closed', 5.50, NOW() - INTERVAL '2 months' + INTERVAL '3 days'),
('Mike Ross', 'closed', 9.00, NOW() - INTERVAL '2 months' + INTERVAL '5 days');

-- Февраль/Март (Средние даты) - CLOSED / CANCELED
INSERT INTO orders (customer_name, status, total_amount, created_at) VALUES
('Harvey Specter', 'closed', 15.00, NOW() - INTERVAL '1 month'),
('Donna Paulsen', 'canceled', 0.00, NOW() - INTERVAL '1 month' + INTERVAL '1 day'),
('Louis Litt', 'closed', 4.50, NOW() - INTERVAL '1 month' + INTERVAL '2 days'),
('Rachel Zane', 'closed', 7.50, NOW() - INTERVAL '1 month' + INTERVAL '5 days'),
('Jessica Pearson', 'closed', 22.00, NOW() - INTERVAL '1 month' + INTERVAL '6 days'),
('Katrina Bennett', 'closed', 3.50, NOW() - INTERVAL '20 days'),
('Alex Williams', 'closed', 6.00, NOW() - INTERVAL '18 days'),
('Samantha Wheeler', 'rejected', 0.00, NOW() - INTERVAL '15 days'), -- Rejected order
('Robert Zane', 'closed', 8.00, NOW() - INTERVAL '14 days'),
('Daniel Hardman', 'closed', 5.00, NOW() - INTERVAL '10 days');

-- Текущая неделя (Недавние) - OPEN / ACCEPTED / CLOSED
INSERT INTO orders (customer_name, status, total_amount, created_at) VALUES
('Walter White', 'closed', 11.00, NOW() - INTERVAL '5 days'),
('Jesse Pinkman', 'accepted', 9.50, NOW() - INTERVAL '4 days'),
('Skyler White', 'closed', 4.00, NOW() - INTERVAL '3 days'),
('Hank Schrader', 'open', 5.50, NOW() - INTERVAL '2 days'),
('Marie Schrader', 'open', 3.50, NOW() - INTERVAL '1 day'),
('Saul Goodman', 'accepted', 25.00, NOW() - INTERVAL '5 hours'),
('Gus Fring', 'open', 12.50, NOW() - INTERVAL '2 hours'),
('Mike Ehrmantraut', 'open', 3.00, NOW() - INTERVAL '1 hour'),
('Tuco Salamanca', 'rejected', 0.00, NOW() - INTERVAL '30 minutes'),
('Lalo Salamanca', 'accepted', 15.50, NOW());

-- Еще 10 рандомных для массы
INSERT INTO orders (customer_name, status, total_amount, created_at) VALUES
('Tony Stark', 'closed', 10.00, NOW() - INTERVAL '40 days'),
('Steve Rogers', 'closed', 5.00, NOW() - INTERVAL '35 days'),
('Natasha Romanoff', 'closed', 8.50, NOW() - INTERVAL '32 days'),
('Bruce Banner', 'closed', 4.00, NOW() - INTERVAL '31 days'),
('Thor Odinson', 'closed', 20.00, NOW() - INTERVAL '30 days'),
('Clint Barton', 'closed', 3.00, NOW() - INTERVAL '29 days'),
('Wanda Maximoff', 'closed', 6.50, NOW() - INTERVAL '28 days'),
('Vision', 'closed', 5.50, NOW() - INTERVAL '27 days'),
('Sam Wilson', 'closed', 7.00, NOW() - INTERVAL '26 days'),
('Bucky Barnes', 'closed', 4.50, NOW() - INTERVAL '25 days');

INSERT INTO order_items (order_id, menu_item_id, quantity, price_at_order, customization) VALUES
-- Old orders
(1, 3, 1, 5.00, '{"sugar": "none"}'), (1, 11, 1, 3.50, NULL), -- Cappuccino + Croissant
(2, 1, 1, 3.00, NULL), -- Espresso
(3, 4, 2, 5.50, NULL), (3, 12, 1, 4.00, NULL), -- 2 Lattes + Muffin
(4, 4, 1, 5.50, '{"milk": "skim"}'),
(5, 9, 1, 6.00, NULL), (5, 1, 1, 3.00, NULL),

-- Mid orders
(6, 5, 2, 6.50, '{"syrup": "extra"}'), -- 2 Vanilla Oat Lattes
-- (7 canceled - no items usually, or items returned)
(8, 2, 1, 4.50, NULL),
(9, 11, 1, 3.50, NULL), (9, 12, 1, 4.00, NULL),
(10, 6, 2, 6.00, NULL), -- Caramel Macchiato x2
(11, 8, 1, 3.50, NULL),

-- Recent orders
(16, 5, 1, 6.50, NULL), (16, 2, 1, 4.50, NULL),
(17, 3, 1, 5.00, NULL), (17, 11, 1, 3.50, NULL),
(19, 4, 1, 5.50, NULL),
(20, 8, 1, 3.50, NULL),
(21, 6, 3, 6.00, NULL), (21, 12, 1, 4.00, NULL), -- Big order
(22, 5, 1, 6.50, NULL), (22, 9, 1, 6.00, NULL),
(23, 1, 1, 3.00, NULL),
(25, 4, 2, 5.50, NULL), (25, 2, 1, 4.50, NULL);

-- Mass fill remaining items for other orders
INSERT INTO order_items (order_id, menu_item_id, quantity, price_at_order) VALUES
(26, 1, 1, 3.00), (27, 2, 1, 4.50), (28, 3, 1, 5.00), (29, 4, 1, 5.50),
(30, 5, 1, 6.50), (31, 6, 1, 6.00), (32, 7, 1, 4.00), (33, 8, 1, 3.50),
(34, 9, 1, 6.00), (35, 10, 1, 5.00);



-- Симуляция того, что закрытые заказы сначала были открыты
INSERT INTO order_status_history (order_id, old_status, new_status, changed_at)
SELECT id, 'open', 'closed', created_at + INTERVAL '10 minutes'
FROM orders WHERE status = 'closed';

INSERT INTO order_status_history (order_id, old_status, new_status, changed_at)
SELECT id, 'open', 'accepted', created_at + INTERVAL '2 minutes'
FROM orders WHERE status = 'accepted';

INSERT INTO order_status_history (order_id, old_status, new_status, changed_at)
SELECT id, 'open', 'canceled', created_at + INTERVAL '5 minutes'
FROM orders WHERE status = 'canceled';


 --ПРИМЕРЫ ДЛЯ НАПИСАНИЯ АВТОМОТИЗАЦИИ или триггеров:   

-- INSERT INTO orders (customer_name, status, total_amount, created_at, updated_at)
-- VALUES 
--     ('Kanat', 'open', 1450, NOW(), NOW());

-- INSERT INTO order_items (menu_item_id, quantity, price_at_order, customization, order_id)
-- VALUES 
--     (2, 1, 1450, '{"syrup": "Popcorn", "extra": "none"}', 1);

-- INSERT INTO price_history (menu_item_id, old_price, new_price, changed_at)
-- VALUES
--     (2, 1450, 1600, NOW());

-- INSERT INTO inventory_transactions (quantity, reason, created_at, inventory_id)
-- VALUES
--     (1, 'order', NOW(), 1);

-- UPDATE inventory SET quantity = quantity -18 WHERE id = 1;






CREATE OR REPLACE FUNCTION log_status_change()
RETURNS TRIGGER AS $$
BEGIN
    IF (OLD.status IS DISTINCT FROM NEW.status) THEN
        INSERT INTO order_status_history (order_id, old_status, new_status)
        VALUES (NEW.id, OLD.status, NEW.status);
        NEW.updated_at = NOW();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_log_status
BEFORE UPDATE ON orders
FOR EACH ROW
EXECUTE FUNCTION log_status_change();

-- 1. Функция для пересчета общей суммы заказа
CREATE OR REPLACE FUNCTION update_order_total_amount()
RETURNS TRIGGER AS $$
BEGIN
    -- Обновляем total_amount в таблице orders, суммируя все позиции этого заказа
    UPDATE orders 
    SET total_amount = (
        SELECT COALESCE(SUM(price_at_order * quantity), 0) 
        FROM order_items 
        WHERE order_id = NEW.order_id
    )
    WHERE id = NEW.order_id;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 2. Вешаем триггер на таблицу order_items
-- Он срабатывает ПОСЛЕ (AFTER) того, как товар добавлен, чтобы сумма уже была в базе
DROP TRIGGER IF EXISTS trigger_update_total ON order_items;
CREATE TRIGGER trigger_update_total
AFTER INSERT OR UPDATE ON order_items
FOR EACH ROW 
EXECUTE FUNCTION update_order_total_amount();

-- 1. Создаем функцию, которая ищет цену в меню
CREATE OR REPLACE FUNCTION fill_order_item_price()
RETURNS TRIGGER AS $$
BEGIN
    -- Проверяем: если цена не передана (равна 0 или NULL)
    IF NEW.price_at_order IS NULL OR NEW.price_at_order = 0 THEN
        -- Берем цену из таблицы menu_items по ID товара
        SELECT price INTO NEW.price_at_order 
        FROM menu_items 
        WHERE id = NEW.menu_item_id;
    END IF;

    -- Если товар не найден в меню, можно выкинуть ошибку (опционально)
    IF NEW.price_at_order IS NULL THEN
        RAISE EXCEPTION 'Item with ID % not found in menu', NEW.menu_item_id;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 2. Вешаем эту функцию на таблицу order_items
-- Она сработает ДО того, как строка будет записана в базу (BEFORE INSERT)
CREATE TRIGGER trigger_auto_fill_price
BEFORE INSERT ON order_items
FOR EACH ROW
EXECUTE FUNCTION fill_order_item_price();

CREATE OR REPLACE FUNCTION update_inventory_on_order_close()
RETURNS TRIGGER AS $$
BEGIN
    -- 1. ЛОГИКА ПРИ ЗАКРЫТИИ ЗАКАЗА
    IF (NEW.status = 'closed' AND OLD.status != 'closed') THEN
        
        -- Сначала ПРОВЕРЯЕМ, хватает ли ингредиентов
        IF EXISTS (
            SELECT 1
            FROM inventory i
            JOIN (
                SELECT mi_ing.inventory_id, SUM(oi.quantity * mi_ing.quantity_required) AS needed
                FROM order_items oi
                JOIN menu_item_ingredients mi_ing ON mi_ing.menu_item_id = oi.menu_item_id
                WHERE oi.order_id = NEW.id
                GROUP BY mi_ing.inventory_id
            ) AS subquery ON i.id = subquery.inventory_id
            WHERE i.quantity < subquery.needed
        ) THEN
            -- Если чего-то не хватает, прерываем всё и выводим ошибку
            RAISE EXCEPTION 'Ошибка: Недостаточно ингредиентов на складе для закрытия заказа #%', NEW.id;
        END IF;

        -- Если проверка прошла успешно — СПИСЫВАЕМ
        WITH dropped_inventory AS (
            UPDATE inventory 
            SET quantity = inventory.quantity - subquery.total_usage
            FROM (
                SELECT 
                    mi_ing.inventory_id, 
                    SUM(oi.quantity * mi_ing.quantity_required) AS total_usage
                FROM order_items oi
                INNER JOIN menu_item_ingredients mi_ing ON mi_ing.menu_item_id = oi.menu_item_id
                WHERE oi.order_id = NEW.id
                GROUP BY mi_ing.inventory_id
            ) AS subquery
            WHERE inventory.id = subquery.inventory_id
            RETURNING subquery.inventory_id, subquery.total_usage
        )
        INSERT INTO inventory_transactions (inventory_id, quantity, reason)
        SELECT inventory_id, -total_usage, 'Order #' || NEW.id
        FROM dropped_inventory;

    -- 2. ЛОГИКА ПРИ ОТМЕНЕ (ВОЗВРАТ ТОВАРА)
    ELSIF (NEW.status = 'canceled' AND OLD.status = 'closed') THEN
        WITH returned_inventory AS (
            UPDATE inventory 
            SET quantity = inventory.quantity + subquery.total_usage
            FROM (
                SELECT 
                    mi_ing.inventory_id, 
                    SUM(oi.quantity * mi_ing.quantity_required) AS total_usage
                FROM order_items oi
                INNER JOIN menu_item_ingredients mi_ing ON mi_ing.menu_item_id = oi.menu_item_id
                WHERE oi.order_id = NEW.id
                GROUP BY mi_ing.inventory_id
            ) AS subquery
            WHERE inventory.id = subquery.inventory_id
            RETURNING subquery.inventory_id, subquery.total_usage
        )
        INSERT INTO inventory_transactions (inventory_id, quantity, reason)
        SELECT inventory_id, total_usage, 'Cancel Order #' || NEW.id
        FROM returned_inventory;
   
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Пересоздаем триггер
DROP TRIGGER IF EXISTS trigger_order_close ON orders;
CREATE TRIGGER trigger_order_close
AFTER UPDATE ON orders
FOR EACH ROW
EXECUTE FUNCTION update_inventory_on_order_close();


