CREATE TYPE order_status AS ENUM ('pending', 'processing', 'closed', 'cancelled');
CREATE TYPE inventory_unit AS ENUM ('kg', 'g', 'liter', 'ml', 'unit');
CREATE TYPE transaction_type AS ENUM ('initial_stock', 'purchase', 'waste', 'adjustment');


CREATE TABLE orders (
                        order_id SERIAL PRIMARY KEY,
                        customer_name VARCHAR(255) NOT NULL,
                        total_amount DECIMAL(10, 2) NOT NULL,
                        status order_status DEFAULT 'pending',
                        created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
                        updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE menu_items (
                            product_id SERIAL PRIMARY KEY,
                            name VARCHAR(255) NOT NULL,
                            description TEXT,
                            price DECIMAL(10, 2) NOT NULL,
                            created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
                            updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE inventory (
                           ingredient_id SERIAL PRIMARY KEY,
                           name VARCHAR(255) NOT NULL,
                           quantity INTEGER NOT NULL,
                           unit inventory_unit,
                           created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
                           updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE order_items (
                            id SERIAL PRIMARY KEY,
                            order_id INTEGER REFERENCES orders(order_id) ON DELETE CASCADE,
                            product_id INTEGER REFERENCES menu_items(product_id) ON DELETE CASCADE,
                            quantity INTEGER NOT NULL,
                            custom_option JSONB,
                            warnings TEXT[]
);

CREATE TABLE menu_item_ingredients (
                                       menu_item_id INTEGER REFERENCES menu_items(product_id) ON DELETE CASCADE,
                                       ingredient_id INTEGER REFERENCES inventory(ingredient_id) ON DELETE CASCADE,
                                       quantity INTEGER NOT NULL,
                                       PRIMARY KEY (menu_item_id, ingredient_id)
);

CREATE TABLE order_status_history (
                                      id SERIAL PRIMARY KEY,
                                      order_id INTEGER REFERENCES orders(order_id) ON DELETE CASCADE,
                                      status order_status,
                                      changed_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE price_history (
                               id SERIAL PRIMARY KEY,
                               menu_item_id INTEGER REFERENCES menu_items(product_id) ON DELETE CASCADE,
                               old_price DECIMAL(10, 2) NOT NULL,
                               new_price DECIMAL(10, 2) NOT NULL,
                               changed_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE inventory_transactions (
                                        id SERIAL PRIMARY KEY,
                                        inventory_id INTEGER REFERENCES inventory(ingredient_id) ON DELETE CASCADE,
                                        quantity_change INTEGER NOT NULL,
                                        transaction_type transaction_type NOT NULL,  -- Используем ENUM вместо VARCHAR
                                        transaction_date TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);


CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_product_id ON order_items(product_id);
CREATE INDEX idx_menu_item_ingredients_menu_item_id ON menu_item_ingredients(menu_item_id);
CREATE INDEX idx_menu_item_ingredients_ingredient_id ON menu_item_ingredients(ingredient_id);
CREATE INDEX idx_order_status_history_order_id ON order_status_history(order_id);
CREATE INDEX idx_price_history_menu_item_id ON price_history(menu_item_id);
CREATE INDEX idx_inventory_transactions_inventory_id ON inventory_transactions(inventory_id);
