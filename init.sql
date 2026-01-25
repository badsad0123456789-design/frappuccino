CREATE TYPE order_status AS ENUM ('open', 'closed', 'canceled');

CREATE TABLE inventory (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50),
    quantity INTEGER,
    unit VARCHAR(50),
    last_updated TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
ALTER TABLE inventory ADD CONSTRAINT check_positiive_inventory CHECK (quantity >= 0);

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


INSERT INTO inventory (name, quantity, unit, last_updated)
VALUES 
    ('Espresso Beans', 5000, 'g', NOW()),
    ('Milk', 10000, 'ml', NOW()),
    ('Sugar', 10000, 'g', NOW()),
    ('Syrup Popcorn', 3000, 'ml', NOW()),
    ('Syrup Hazelnuts', 3000, 'ml', NOW()),
    ('Syrup Chocolate', 3000, 'ml', NOW()),
    ('Water', 10000, 'ml', NOW()),

    ('Tapioca Pearls', 5000, 'g', NOW()),
    ('Black Tea', 2000, 'g', NOW()),
    ('Syrup Sugar', 3000, 'ml', NOW()),

    ('Small Cups', 300, 'pcs', NOW()),
    ('Small Lids', 300, 'pcs', NOW()),
    ('Medium Cups', 300, 'pcs', NOW()),
    ('Medium Lids', 300, 'pcs', NOW()),
    ('Large Cups', 300, 'pcs', NOW()),
    ('Large Lids', 300, 'pcs', NOW()),
    ('Tubes', 300, 'pcs', NOW()),

    ('Nuts', 80, 'pcs', NOW()),
    ('Donuts', 50, 'pcs', NOW()),
    ('Sandwiches', 30, 'pcs', NOW()),
    ('Hot-Dogs', 30, 'pcs', NOW());


INSERT INTO menu_items (name, description, price, category, tags, is_available) 
VALUES
    ('Espresso', 'Classic Espresso: A concentrated energy boost with a dense golden crema, rich aroma, and a deep balance of chocolatey bitterness.', 990, 'Coffee', ARRAY['hot', 'caffeine'], true),
    ('Latte', 'Latte: A smooth blend of rich espresso and velvety steamed milk, topped with a light layer of foam. Perfect for a creamy, mild coffee break.', 1450, 'Coffee', ARRAY['hot', 'caffeine', 'milk'], true),
    ('Capuccino', 'Cappuccino: A bold shot of espresso topped with equal parts steamed milk and a thick, airy layer of foam. Rich, creamy, and classic.', 1350, 'Coffee', ARRAY['hot', 'more caffeine', 'small milk'], true),
    ('Green Tea', 'Organic green tea from Japan', 800, 'Tea', ARRAY['hot', 'healthy'], true),
    ('Chocolate Muffin', 'Rich chocolate muffin with chips', 600, 'Bakery', ARRAY['sweet', 'snack'], true),
    ('Croissant', 'Classic buttery French pastry', 550, 'Bakery', ARRAY['snack', 'breakfast'], true),
    ('Iced Caramel Latte', 'Espresso with cold milk and caramel', 1600, 'Coffee', ARRAY['cold', 'sweet'], true),
    ('Black Tea', 'Strong Assam black tea', 700, 'Tea', ARRAY['hot', 'classic'], true);

INSERT INTO menu_item_ingredients (inventory_id, quantity_required, menu_item_id)
VALUES 
    (1, 18, 1),
    (7, 40, 1),

    (1, 18, 2),  
    (7, 40, 2),  
    (2, 250, 2), 
    (13, 1, 2),  
    (14, 1, 2),
   
    (1, 36, 3),
    (7, 40, 3),
    (2, 200, 3),
    (13, 1, 3),
    (14, 1, 3),
    (9, 3, 4),   -- Зеленый чай (3г) на порцию
    (19, 1, 5),  -- 1 Маффин
    (20, 1, 6),  -- 1 Круассан

    (1, 18, 7),  -- Кофе для айс латте
    (2, 200, 7), -- Молоко для айс латте
    (6, 20, 7);  -- Сироп шоколад (вместо карамели для примера)

INSERT INTO price_history (menu_item_id, old_price, new_price, changed_at) 
VALUES
    (1, 900, 990, NOW() - INTERVAL '2 months'),
    (2, 1300, 1450, NOW() - INTERVAL '1 month'),
    (3, 1200, 1350, NOW() - INTERVAL '15 days'),
    (4, 750, 800, NOW() - INTERVAL '3 months'),
    (5, 550, 600, NOW() - INTERVAL '10 days');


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


