CREATE TYPE order_status AS ENUM ('open', 'closed', 'canceled');

CREATE TABLE inventory (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50),
    quantity INTEGER,
    unit VARCHAR(50),
    last_updated TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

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
    menu_item_id INTEGER REFERENCES menu_items(id)
    old_price DECIMAL,
    new_price DECIMAL,
    changed_at TIMESTAMP WITH TIME ZONE DEFAULT()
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
