CREATE TABLE dishes (
id SERIAL PRIMARY KEY,
restaurant_id INT NOT NULL,
name VARCHAR(100) NOT NULL,
price DECIMAL,
FOREIGN KEY (restaurant_id) REFERENCES restaurants(id)
);
