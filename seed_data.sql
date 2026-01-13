INSERT INTO expenses (user_id, title, amount, category, description, date) VALUES
('user123', 'Grocery Shopping', 150.50, 'Food', 'Weekly groceries at supermarket', '2026-01-12'),
('user123', 'Gas Station', 45.00, 'Transport', 'Fuel for car', '2026-01-10'),
('user123', 'Restaurant Dinner', 85.50, 'Dining', 'Dinner with friends at Italian restaurant', '2026-01-11'),
('user123', 'Electricity Bill', 120.00, 'Utilities', 'Monthly electricity bill', '2026-01-05'),
('user123', 'Coffee Shop', 5.50, 'Food', 'Morning coffee', '2026-01-12'),
('user123', 'Phone Bill', 45.00, 'Utilities', 'Monthly phone bill', '2026-01-08'),
('user123', 'Car Wash', 15.00, 'Transport', 'Weekly car wash service', '2026-01-13');

SELECT COUNT(*) AS total_records_inserted FROM expenses;
SELECT 'Seed data inserted successfully!' AS status;
