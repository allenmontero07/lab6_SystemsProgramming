-- 1. Insert Users
INSERT INTO users (username, email, password) VALUES
('johndoe', 'john@example.com', 'hashed_pass_123'),
('mariesmith', 'marie@gmail.com', 'secure_pw_456'),
('foodie_king', 'king@food.com', 'password789')
ON CONFLICT (email) DO NOTHING;

-- 2. Insert Restaurants
INSERT INTO restaurants (name, location, cuisine_type) VALUES
('The Italian Bistro', '123 Pasta Lane, Rome', 'Italian'),
('Sushi Zen', '456 Sakura St, Tokyo', 'Japanese'),
('Burger Heaven', '789 Grill Ave, New York', 'American')
ON CONFLICT DO NOTHING;

-- 3. Insert Dishes
INSERT INTO dishes (restaurant_id, name, price) VALUES
((SELECT id FROM restaurants WHERE name = 'The Italian Bistro'), 'Margherita Pizza', 12.50),
((SELECT id FROM restaurants WHERE name = 'The Italian Bistro'), 'Lasagna Bolognese', 15.00),
((SELECT id FROM restaurants WHERE name = 'Sushi Zen'), 'Salmon Nigiri', 18.00),
((SELECT id FROM restaurants WHERE name = 'Sushi Zen'), 'Dragon Roll', 22.50),
((SELECT id FROM restaurants WHERE name = 'Burger Heaven'), 'Classic Cheeseburger', 10.99),
((SELECT id FROM restaurants WHERE name = 'Burger Heaven'), 'Truffle Fries', 6.50);

-- 4. Insert Reviews
INSERT INTO reviews (user_id, dish_id, rating, comment) VALUES
((SELECT id FROM users WHERE email = 'john@example.com'), (SELECT id FROM dishes WHERE name = 'Margherita Pizza'), 5, 'The best pizza I have ever had! Authentic crust.'),
((SELECT id FROM users WHERE email = 'marie@gmail.com'), (SELECT id FROM dishes WHERE name = 'Salmon Nigiri'), 4, 'Very fresh fish, but a bit expensive.'),
((SELECT id FROM users WHERE email = 'king@food.com'), (SELECT id FROM dishes WHERE name = 'Classic Cheeseburger'), 5, 'Juiciest burger in town. Highly recommend.'),
((SELECT id FROM users WHERE email = 'john@example.com'), (SELECT id FROM dishes WHERE name = 'Truffle Fries'), 3, 'Fries were a bit salty, but the truffle oil was great.');


