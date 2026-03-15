CREATE TABLE reviews (
id SERIAL PRIMARY KEY,
user_id INT NOT NULL,
dish_id INT NOT NULL,
rating INT CHECK (rating BETWEEN 1 AND 5),
comment TEXT,
created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
FOREIGN KEY (user_id) REFERENCES users(id),
FOREIGN KEY (dish_id) REFERENCES dishes(id)
);
