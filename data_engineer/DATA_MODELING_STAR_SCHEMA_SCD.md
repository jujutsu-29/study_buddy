# Data Modeling — Star Schema & Slowly Changing Dimensions

## 1. OLTP vs OLAP — The Foundation

| | OLTP | OLAP |
|:---|:---|:---|
| **Full Name** | Online Transaction Processing | Online Analytical Processing |
| **Purpose** | Run the application (writes) | Analyze historical data (reads) |
| **Schema** | Normalized (many small tables) | Denormalized (fewer, wider tables) |
| **Operations** | INSERT, UPDATE, DELETE | SELECT with aggregations |
| **Query Size** | Many small, fast queries | Few massive, complex queries |
| **Data** | Current state (what's happening now) | Historical (what happened over time) |
| **Examples** | MySQL/Postgres powering your app backend | Snowflake, BigQuery, Redshift, Gold Layer |

**You (Data Engineer) = the bridge between them.**
```
[OLTP - App DB] → ETL Pipeline (YOU) → [OLAP - Data Warehouse / Gold Layer]
  Normalized                                Denormalized, modeled for analytics
```

---

## 2. Star Schema

### What It Is
A way of organizing data in OLAP systems using two types of tables: **Fact** and **Dimension**. The visual shape looks like a star — fact table in the center, dimensions radiating outward.

```
              dim_date
                 │
dim_customer ────┼──── fact_orders ──── dim_product
                 │
              dim_location
```

### Fact Tables (The "What Happened")
- Stores **measurable events** — things that actually occurred
- Contains **metrics/measures** = numbers you aggregate (revenue, quantity, duration)
- Contains **foreign keys** pointing to dimension tables
- Usually very large (millions/billions of rows)
- Examples: `fact_orders`, `fact_shipments`, `fact_page_views`

**Rule:** Fact tables should contain ONLY foreign keys and numeric measures. No descriptive text.

### Dimension Tables (The "Context")
- Stores **descriptive attributes** — who, what, where, when
- Contains text/categorical data used to filter and group
- Usually small and slowly changing
- Examples: `dim_customer`, `dim_product`, `dim_date`, `dim_location`

### Example: Zomato Orders

**`fact_orders`**
| order_id | customer_id | restaurant_id | date_id | location_id | order_amount | delivery_time_mins |
|:---|:---|:---|:---|:---|:---|:---|
| 1001 | C42 | R88 | D20261020 | L07 | 450 | 32 |

**`dim_customer`**
| customer_id | name | age_group | membership_tier | is_prime_member |
|:---|:---|:---|:---|:---|
| C42 | Raj | 25-34 | Gold | True |

**`dim_date`** (pre-built for ALL dates — see below for why)
| date_id | full_date | day_of_week | month | quarter | year | is_weekend | is_holiday |
|:---|:---|:---|:---|:---|:---|:---|:---|
| D20261020 | 2026-10-20 | Tuesday | October | Q4 | 2026 | No | No |

### Why dim_date Exists
Pre-computes date attributes (is_weekend, quarter, fiscal_year, is_month_end, season) ONCE. Without it, every query would re-calculate date math on billions of rows, every time.

```sql
-- With dim_date (fast, clean)
SELECT d.quarter, d.is_weekend, SUM(f.order_amount)
FROM fact_orders f
JOIN dim_date d ON f.date_id = d.date_id
GROUP BY d.quarter, d.is_weekend;
```

---

## 3. The Grain — Most Important Concept

**Grain = What does ONE row in the fact table represent?**

You MUST define grain before building anything. It is the atomic unit of your data.

- `fact_orders` grain = one order placed by one customer at one restaurant at one point in time
- `fact_order_items` grain = one item within one order (finer grain)
- `fact_daily_stock_prices` grain = one stock ticker on one calendar day

**Grain Violation:** Mixing grains (some rows = one order, some rows = one item) causes wrong SUM() results that are nearly impossible to debug. Never mix grains.

---

## 4. Slowly Changing Dimensions (SCD)

**The Problem:** Dimension data changes over time. Raj lives in Mumbai. He moves to Bangalore. What do you do with `dim_customer`?

### SCD Type 1 — Overwrite (No History)
```sql
UPDATE dim_customer SET city = 'Bangalore' WHERE customer_id = 'C42';
```
- Old value is permanently gone
- **Use when:** History doesn't matter (fixing a typo, updating phone number)
- **Problem:** Cannot answer "What were Raj's orders when he lived in Mumbai?"

### SCD Type 2 — Add New Row (Full History) ⭐ Most Important
Add a new row for the change. Mark the old row as expired.

| surrogate_key | customer_id | name | city | start_date | end_date | is_current |
|:---|:---|:---|:---|:---|:---|:---|
| 1 | C42 | Raj | Mumbai | 2024-01-01 | 2026-10-20 | **False** |
| 2 | C42 | Raj | Bangalore | 2026-10-21 | 9999-12-31 | **True** |

**Key columns added:**
- `start_date` / `end_date` — validity period of this version
- `is_current` — quick flag for the latest record
- `surrogate_key` — new system-generated unique ID per version

**The `9999-12-31` trick:** Open-ended (current) rows use a far-future date for easy BETWEEN queries.

**Fact table links to surrogate_key, NOT the natural key (customer_id).**

**Timeline behavior:**
```
Jan order  → surrogate_key = 1 (Mumbai)   ← Historical order preserved correctly
Nov order  → surrogate_key = 2 (Bangalore) ← New order links to new address
```

**Use when:** History matters. Customer address changes, employee department changes, product category changes.

### SCD Type 3 — Add Column (One Level of History)
| customer_id | name | current_city | previous_city |
|:---|:---|:---|:---|
| C42 | Raj | Bangalore | Mumbai |

- Stores only current + one previous value
- Simple but limited — a second move overwrites previous_city and Mumbai is lost forever
- Rarely used in practice

### SCD Decision Table

| Scenario | Pattern |
|:---|:---|
| Fix a data error, history irrelevant | SCD Type 1 |
| Track changes over time (address, department) | SCD Type 2 |
| Only need current + one previous value | SCD Type 3 |
| Price at moment of transaction | Store directly in fact table |
| Rapidly changing values (stock prices) | Periodic snapshot fact table |

---

## 5. Surrogate Key vs Natural Key

| | Natural Key | Surrogate Key |
|:---|:---|:---|
| **Definition** | Business identifier (customer_id from source system) | System-generated ID (auto-increment or UUID) |
| **Example** | `C42`, `AMZN`, `ORDER-1001` | `1`, `2`, `3` (integer) |
| **Stable?** | Can change in source system | Never changes |
| **Unique in SCD 2?** | No (multiple versions of same entity) | Yes (each version gets its own key) |

**Rule:** In a data warehouse, always use surrogate keys in fact tables to link to dimensions. Never use natural keys directly — they break with SCD Type 2.

---

## 6. Patterns for Volatile/Rapidly Changing Data

### Store at Transaction Time (Most Common for Price)
```
fact_orders:
| order_id | product_id | quantity | unit_price_at_sale | total_amount |
```
Capture the value AT the moment the event occurred. No need to look it up from a dimension later.

### Periodic Snapshot Fact Table (Stock Prices, Daily Balances)
When the value itself IS the event (not an attribute of an entity):
```
fact_stock_prices:
| stock_id | date_id | open_price | close_price | high | low | volume |
```
One row per entity per time period. Used for time-series analysis.

---

## 7. Top Resources & Blogs
- [Kimball Group — The Bible of Dimensional Modeling](https://www.kimballgroup.com/data-warehouse-business-intelligence-resources/kimball-techniques/dimensional-modeling-techniques/)
- [dbt Blog — Dimensional Modeling in the Modern Data Stack](https://docs.getdbt.com/blog/kimball-dimensional-model)
- [Towards Data Science — SCD Types Explained with Examples](https://towardsdatascience.com/slowly-changing-dimensions-scd-types-explained-8b82eba16bb1)

---

## 8. Interview Questions

### Conceptual
1. **Q: What is the difference between OLTP and OLAP?**
   *A: OLTP is the production app database — normalized, optimized for fast writes, stores current state. OLAP is the analytics warehouse — denormalized, optimized for complex read queries, stores historical data. Data Engineers move data from OLTP to OLAP via ETL pipelines.*

2. **Q: What is the grain of a fact table and why does it matter?**
   *A: Grain defines what one row represents — the atomic unit of the fact table. It must be defined before building and must be consistent. Mixing grains causes incorrect aggregations that are very hard to debug.*

3. **Q: What is the difference between a fact table and a dimension table?**
   *A: Fact table stores measurable events (numbers + foreign keys). Dimension table stores descriptive context (attributes used to filter/group). Fact is wide and deep; dimension is smaller and descriptive.*

4. **Q: What is a surrogate key and why do you need it in SCD Type 2?**
   *A: In SCD Type 2, the same customer_id can have multiple rows (one per version). The natural key is no longer unique. A surrogate key is a system-generated ID that uniquely identifies each version. The fact table links to the surrogate key so historical records correctly point to the right version of a dimension.*

5. **Q: What is SCD Type 2 and when would you use it?**
   *A: SCD Type 2 adds a new row for each change instead of overwriting. Uses start_date/end_date and is_current flag to track versions. Use when historical accuracy matters — customer address, employee department, product category. Historical fact records automatically link to the correct version via surrogate key.*

### Scenario-Based (Amazon-Style)
6. **Q: Design a star schema for Amazon's order fulfillment system.**
   *A: fact_shipments (shipment_cost, weight_kg, delivery_days, is_on_time) → dim_customer, dim_product, dim_warehouse (origin), dim_location (destination), dim_date, dim_carrier*

7. **Q: A customer's city changes. How do you handle this in your data warehouse?**
   *A: SCD Type 2 — add new row with new city, set end_date on old row, update is_current. Historical orders retain their link to the old surrogate key (old city). New orders link to the new surrogate key.*

8. **Q: Why not just store the date column directly in the fact table instead of a date dimension?**
   *A: dim_date pre-computes date attributes (is_weekend, quarter, fiscal_year, is_holiday) once. Without it, every query re-calculates date math on billions of rows. Also enables filtering by business-specific attributes like fiscal quarters that differ from calendar quarters.*
