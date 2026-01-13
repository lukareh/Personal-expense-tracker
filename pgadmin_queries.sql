CREATE TABLE expenses (
    id SERIAL PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    title VARCHAR(255) NOT NULL,
    amount DECIMAL(12, 2) NOT NULL,
    category VARCHAR(100) NOT NULL,
    description TEXT,
    date DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO expenses (user_id, title, amount, category, description, date)
VALUES ('user123', 'Grocery Shopping', 150.50, 'Food', 'Weekly groceries', '2026-01-12');

INSERT INTO expenses (user_id, title, amount, category, description, date) VALUES
('user123', 'Gas Station', 45.00, 'Transport', 'Fuel for car', '2026-01-10'),
('user123', 'Coffee Shop', 5.50, 'Food', 'Morning coffee', '2026-01-12'),
('user123', 'Electricity Bill', 120.00, 'Utilities', 'Monthly bill', '2026-01-05'),
('user456', 'Gym Membership', 50.00, 'Health', 'Monthly gym fee', '2026-01-01');

SELECT * FROM expenses;

SELECT * FROM expenses WHERE id = 1;

SELECT * FROM expenses WHERE user_id = 'user123';

SELECT * FROM expenses WHERE category = 'Food';

SELECT COUNT(*) as total FROM expenses;

SELECT user_id, SUM(amount) as total_spent
FROM expenses
GROUP BY user_id;

SELECT category, SUM(amount) as total
FROM expenses
GROUP BY category
ORDER BY total DESC;

UPDATE expenses
SET amount = 160.00, description = 'Updated groceries'
WHERE id = 1;

UPDATE expenses
SET category = 'Food & Drinks'
WHERE category = 'Food';

DELETE FROM expenses WHERE id = 1;

SELECT * FROM expenses WHERE amount > 100;

SELECT * FROM expenses WHERE title LIKE '%Coffee%';

SELECT * FROM expenses ORDER BY amount DESC LIMIT 5;

SELECT * FROM expenses 
WHERE date >= DATE_TRUNC('month', CURRENT_DATE);

INSERT INTO expenses (user_id, title, amount, category, description, date)
VALUES ('testuser', 'Test Purchase', 99.99, 'Shopping', 'Test item', CURRENT_DATE);

SELECT * FROM expenses WHERE user_id = 'testuser';

UPDATE expenses 
SET amount = 75.00 
WHERE user_id = 'testuser';

SELECT * FROM expenses WHERE user_id = 'testuser';

DELETE FROM expenses WHERE user_id = 'testuser';

SELECT * FROM expenses WHERE user_id = 'testuser';
