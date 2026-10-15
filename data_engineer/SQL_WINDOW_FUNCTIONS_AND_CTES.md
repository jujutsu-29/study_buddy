# SQL Window Functions & CTEs (Common Table Expressions)

## 1. Common Table Expressions (CTEs)

### In-Depth Theory
A Common Table Expression (CTE) provides a temporary result set that you can reference within a `SELECT`, `INSERT`, `UPDATE`, or `DELETE` statement. CTEs are defined using the `WITH` clause. They are particularly useful for breaking down complex queries into simpler, more readable blocks.

**Why use CTEs over Subqueries?**
1. **Readability:** CTEs allow you to name subqueries and read the main query top-to-bottom.
2. **Reusability:** You can reference a CTE multiple times within the same main query.
3. **Recursion:** CTEs can be recursive (referencing themselves), which is impossible with standard subqueries. This is used for hierarchical data (e.g., organizational charts, graph traversals).

### Examples

**Basic CTE:**
```sql
WITH HighEarners AS (
    SELECT employee_id, first_name, last_name, salary
    FROM employees
    WHERE salary > 100000
)
SELECT * 
FROM HighEarners 
WHERE last_name LIKE 'S%';
```

**Multiple CTEs:**
```sql
WITH DepartmentTotals AS (
    SELECT department_id, SUM(salary) as total_salary
    FROM employees
    GROUP BY department_id
),
DepartmentCount AS (
    SELECT department_id, COUNT(employee_id) as emp_count
    FROM employees
    GROUP BY department_id
)
SELECT t.department_id, t.total_salary, c.emp_count
FROM DepartmentTotals t
JOIN DepartmentCount c ON t.department_id = c.department_id;
```

---

## 2. Window Functions

### In-Depth Theory
Window functions perform calculations across a set of table rows that are somehow related to the current row. Unlike aggregate functions (like `SUM()` with `GROUP BY`), window functions do **not** cause rows to become grouped into a single output row; the rows retain their separate identities.

**Syntax Structure:**
```sql
window_function_name(expression) OVER (
    [PARTITION BY partition_expression, ...]
    [ORDER BY sort_expression [ASC | DESC], ...]
    [ROWS or RANGE frame_clause]
)
```

**Key Components:**
- **PARTITION BY:** Divides the result set into partitions (groups) to which the window function is applied. If omitted, the function treats the whole result set as a single partition.
- **ORDER BY:** Defines the logical order of the rows within each partition.
- **Frame Clause (ROWS/RANGE):** Defines a subset of rows within the partition (the "window frame") to evaluate the function over (e.g., "running total from the start of the partition up to the current row").

### Common Window Functions
1. **Ranking:** 
   - `ROW_NUMBER()`: Unique sequential integer starting at 1.
   - `RANK()`: Rank with gaps (e.g., 1, 2, 2, 4).
   - `DENSE_RANK()`: Rank without gaps (e.g., 1, 2, 2, 3).
2. **Value:** 
   - `LAG(col, offset, default)`: Access data from a previous row in the same result set.
   - `LEAD(col, offset, default)`: Access data from a subsequent row.
   - `FIRST_VALUE()`, `LAST_VALUE()`
3. **Aggregate:** 
   - `SUM()`, `AVG()`, `COUNT()`, `MAX()`, `MIN()` used with `OVER()`.

### Examples

**Ranking (ROW_NUMBER vs RANK vs DENSE_RANK):**
```sql
SELECT 
    department_id, 
    salary,
    ROW_NUMBER() OVER(PARTITION BY department_id ORDER BY salary DESC) as row_num,
    RANK() OVER(PARTITION BY department_id ORDER BY salary DESC) as rank_val,
    DENSE_RANK() OVER(PARTITION BY department_id ORDER BY salary DESC) as dense_rank_val
FROM employees;
```

**Calculating Running Total:**
```sql
SELECT 
    order_date,
    order_amount,
    SUM(order_amount) OVER (ORDER BY order_date ROWS UNBOUNDED PRECEDING) as running_total
FROM orders;
```

**Finding Year-over-Year Growth using LAG:**
```sql
WITH YearlySales AS (
    SELECT EXTRACT(YEAR FROM order_date) as year, SUM(amount) as total_sales
    FROM sales
    GROUP BY EXTRACT(YEAR FROM order_date)
)
SELECT 
    year, 
    total_sales,
    LAG(total_sales, 1) OVER (ORDER BY year) as prev_year_sales,
    (total_sales - LAG(total_sales, 1) OVER (ORDER BY year)) / LAG(total_sales, 1) OVER (ORDER BY year) * 100 as yoy_growth
FROM YearlySales;
```

---

## 2.5 Key Clarifications & Advanced Concepts

### `GROUP BY` vs Standard `ORDER BY`
- **`GROUP BY` (The Aggregator):** Collapses multiple rows that share values into a single summary row. It changes the shape and number of rows (e.g., getting the sum of sales per day).
- **`ORDER BY` (The Sorter):** Simply sorts the final result set. It does not change the number of rows or aggregate data; it only changes presentation sequence.

### Window Functions vs `GROUP BY`
Standard `GROUP BY` collapses rows so they lose their individual identity. A window function (`OVER(...)`) allows you to group data into "partitions" to do math (like sums or averages) *without* collapsing the rows. Each original row retains its identity and gets the calculated result appended to it.

### `ORDER BY` inside `OVER()`
When placed inside a window function, `ORDER BY` gives a logical sequence to the rows within that partition. 
- For **Ranking Functions** (`ROW_NUMBER()`, `RANK()`), it simply orders the rows to know who is 1st, 2nd, 3rd, etc.
- For **Aggregate Functions** (`SUM()`, `AVG()`, `MAX()`), adding an `ORDER BY` secretly activates a default **Frame Clause** ("from the start of the partition up to the current row"). This is what creates a "Running Total" or "Running Average".

### The Frame Clause (`ROWS` / `RANGE`)
The frame clause allows you to explicitly define the window of rows an aggregate function should look at.
- **Syntax:** `ROWS BETWEEN <Start> AND <End>`
- **Example (3-Day Rolling Average):** `ROWS BETWEEN 2 PRECEDING AND CURRENT ROW`
- **`ROWS` vs `RANGE`:** `ROWS` strictly counts physical rows (e.g., exactly 2 rows back). `RANGE` looks at the logical value (e.g., exactly 2 days back, even if rows are missing).

---

## 3. Top Resources & Blogs
- [PostgreSQL Official Documentation on Window Functions](https://www.postgresql.org/docs/current/tutorial-window.html)
- [Mode Analytics: SQL Window Functions](https://mode.com/sql-tutorial/sql-window-functions/)
- [Use the Index, Luke! (Performance aspects of window functions)](https://use-the-index-luke.com/)

---

## 4. Data Engineer Interview Questions

### Easy to Medium
1. **Q: What is the difference between `RANK()`, `DENSE_RANK()`, and `ROW_NUMBER()`?**
   *Answer:* `ROW_NUMBER()` always assigns unique integers sequentially (1, 2, 3, 4). `RANK()` assigns the same rank to identical values, but skips subsequent ranks (1, 2, 2, 4). `DENSE_RANK()` assigns the same rank to identical values without skipping ranks (1, 2, 2, 3).
2. **Q: How do you find the second highest salary in each department?**
   *Answer:* Use a CTE with `DENSE_RANK() OVER (PARTITION BY department_id ORDER BY salary DESC)`, then select where the rank is 2.
3. **Q: Can you use a Window Function in a `WHERE` clause?**
   *Answer:* No. Window functions are evaluated *after* the `WHERE` clause (and `GROUP BY` / `HAVING`). To filter based on a window function result, you must wrap it in a CTE or Subquery.

### Hard / Practical Scenarios
4. **Q: How would you identify "gaps" in sequential data (e.g., missing log sequence numbers)?**
   *Answer:* Use `LEAD()` or `LAG()` to compare the current sequence number with the next/previous one. If `next_val - current_val > 1`, a gap exists.
5. **Q: Explain how to calculate a 7-day rolling average using window functions.**
   *Answer:* `AVG(daily_sales) OVER (ORDER BY date_col ROWS BETWEEN 6 PRECEDING AND CURRENT ROW)`.
6. **Q: We have a table of user logins. How do you find the longest streak of consecutive days a user logged in?**
   *Answer:* This is a classic "gaps and islands" problem. 
   - First, get distinct login dates per user. 
   - Assign a `ROW_NUMBER()` ordered by date. 
   - Subtract the `ROW_NUMBER()` (as days) from the login date. Consecutive dates will yield the same result date (the "island" identifier). 
   - Group by user and this "island" identifier, count the rows, and find the max count.
