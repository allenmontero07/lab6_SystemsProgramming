
DELETE FROM reviews WHERE comment IN ('The best pizza I have ever had! Authentic crust.', 'Very fresh fish, but a bit expensive.', 'Juiciest burger in town. Highly recommend.', 'Fries were a bit salty, but the truffle oil was great.');
DELETE FROM dishes WHERE name IN ('Margherita Pizza', 'Lasagna Bolognese', 'Salmon Nigiri', 'Dragon Roll', 'Classic Cheeseburger', 'Truffle Fries');
DELETE FROM restaurants WHERE name IN ('The Italian Bistro', 'Sushi Zen', 'Burger Heaven');
DELETE FROM users WHERE email IN ('john@example.com', 'marie@gmail.com', 'king@food.com');