CREATE TYPE order_status AS ENUM ('pending', 'processing', 'completed', 'cancelled');
CREATE TYPE payment_method AS ENUM ('cash', 'credit_card', 'paypal', 'mobile_payment');
CREATE TYPE inventory_unit AS ENUM ('kg', 'g', 'liter', 'ml', 'unit');

CREATE TABLE orders (
                        id SERIAL PRIMARY KEY,
                        customer_name VARCHAR(255) NOT NULL,
                        total_amount DECIMAL(10, 2) NOT NULL,
                        status order_status DEFAULT 'pending',
                        payment_method payment_method NOT NULL,
                        created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
                        updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE menu_items (
                            id SERIAL PRIMARY KEY,
                            name VARCHAR(255) NOT NULL,
                            description TEXT,
                            price DECIMAL(10, 2) NOT NULL,
                            category VARCHAR(255),
                            created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
                            updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE inventory (
                           id SERIAL PRIMARY KEY,
                           name VARCHAR(255) NOT NULL,
                           quantity INTEGER NOT NULL,
                           price DECIMAL(10, 2) NOT NULL,
                           unit inventory_unit,
                           created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
                           updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE order_items (
                             id SERIAL PRIMARY KEY,
                             order_id INTEGER REFERENCES orders(id) ON DELETE CASCADE,
                             menu_item_id INTEGER REFERENCES menu_items(id) ON DELETE CASCADE,
                             quantity INTEGER NOT NULL,
                             price DECIMAL(10, 2) NOT NULL,
                             customization JSONB
);

CREATE TABLE menu_item_ingredients (
                                       menu_item_id INTEGER REFERENCES menu_items(id) ON DELETE CASCADE,
                                       ingredient_id INTEGER REFERENCES inventory(id) ON DELETE CASCADE,
                                       quantity INTEGER NOT NULL,
                                       PRIMARY KEY (menu_item_id, ingredient_id)
);

CREATE TABLE order_status_history (
                                      id SERIAL PRIMARY KEY,
                                      order_id INTEGER REFERENCES orders(id) ON DELETE CASCADE,
                                      status order_status,
                                      changed_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE price_history (
                               id SERIAL PRIMARY KEY,
                               menu_item_id INTEGER REFERENCES menu_items(id) ON DELETE CASCADE,
                               old_price DECIMAL(10, 2) NOT NULL,
                               new_price DECIMAL(10, 2) NOT NULL,
                               changed_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE inventory_transactions (
                                        id SERIAL PRIMARY KEY,
                                        inventory_id INTEGER REFERENCES inventory(id) ON DELETE CASCADE,
                                        quantity_change INTEGER NOT NULL,
                                        transaction_type VARCHAR(50),
                                        transaction_date TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_menu_item_id ON order_items(menu_item_id);
CREATE INDEX idx_menu_item_ingredients_menu_item_id ON menu_item_ingredients(menu_item_id);
CREATE INDEX idx_menu_item_ingredients_ingredient_id ON menu_item_ingredients(ingredient_id);
CREATE INDEX idx_order_status_history_order_id ON order_status_history(order_id);
CREATE INDEX idx_price_history_menu_item_id ON price_history(menu_item_id);
CREATE INDEX idx_inventory_transactions_inventory_id ON inventory_transactions(inventory_id);