# My Data Engineering Learning State

## Current Week
* **Primary topic:** SQL (Advanced - Indexes, Query Plans, Transactions)
* **Secondary topic:** Data Modeling (Dimensional Modeling)
* **SQL problems:** Next - Correlated Subqueries and Advanced JOINs
* **PySpark exercise:** COMPLETED (Fundamentals and Tuning)
* **Revision:** SQL_WINDOW_FUNCTIONS_AND_CTES.md (DONE)

## Biggest Current Gaps
1. **SQL Advanced (Indexes, Query Plans, Transactions, Isolation Levels)** - Importance: High. Currently at Level 2.
2. **Data Modeling (Star Schema, SCD Types)** - Importance: High. Currently at Level 2.
3. **Data Warehousing Concepts** - Importance: High. Resume claims exposure but never validated.

## Progress Tracking

| Domain | Topic | Current Level | Evidence | Confidence | Target | Last Tested | Next Action |
| ------ | ----- | ------------- | -------- | ---------- | ------ | ----------- | ----------- |
| 1. SQL | Fundamentals | 5 | Solved LC 182, 183, 181 (multiple approaches) | High | 6 | 2026-10-16 | Advanced topics |
| 1. SQL | Intermediate (JOINs, Window) | 5 | Solved LC 176, 184, 185 Hard, 1321 frame clause | High | 6 | 2026-10-20 | Practice harder |
| 1. SQL | Advanced (Indexes, Perf) | 2 | Not yet studied | Low | 5 | Never | Study Next |
| 2. Python | Fundamentals | 4 | Resume, Projects (AI, rolespot) | Med | 6 | Never | Diagnostic Qs |
| 2. Python | DE Specific (boto3, pandas) | 2 | Resume exposure | Low | 6 | Never | Diagnostic Qs |
| 3. Data Modeling | Star Schema, SCD | 2 | Resume (Bronze/Silver/Gold) | Low | 5 | Never | Diagnostic Qs |
| 4. PySpark | Fundamentals and DF API | 5 | Mastered DAG, Hierarchy, Joins | High | 6 | 2026-09-27 | Practical Project |
| 4. PySpark | Advanced and Perf Tuning | 5 | Mastered SMJ, Skew, Caching | High | 6 | 2026-09-27 | Practical Project |
| 5. Storage | Formats (Parquet, Delta) | 3 | Resume (Delta Lake) | Low | 5 | Never | Diagnostic Qs |
| 6. Lakehouse | Medallion Arch | 3 | Resume | Med | 6 | Never | Diagnostic Qs |
| 7. ETL/Pipelines | Batch, Incremental | 3 | Resume (Pipelines) | Med | 6 | Never | Diagnostic Qs |
| 8. Orchestration | DAGs, Scheduling | 3 | Resume (Retry, DAGs) | Med | 5 | Never | Diagnostic Qs |
| 9. Streaming | Kafka, Spark Streaming | 1 | None | High | 4 | Never | Assess Gap |
| 10. Cloud (AWS) | S3, Lambda, IAM | 3 | Cert (AWS Cloud DE), Project | Med | 5 | Never | Diagnostic Qs |
| 10. Cloud (Azure) | Fabric, App Reg | 3 | Resume (Humming Bird) | Med | 5 | Never | Diagnostic Qs |
| 11. Databases | Postgres, SQL Server | 3 | Projects (pgvector, Node.js) | Med | 5 | Never | Diagnostic Qs |
| 12. Warehousing | Concepts, Snowflake | 2 | Resume | Low | 5 | Never | Diagnostic Qs |
| 13. Data Quality | Validation, Lineage | 2 | Resume | Low | 5 | Never | Diagnostic Qs |
| 14. Governance | Catalog, PII | 1 | Resume | Low | 4 | Never | Assess Gap |
| 15. DevOps | Git, CI/CD, Docker | 3 | Projects (GitHub Actions) | Med | 4 | Never | Validate |
| 16. Sys Design | Batch, ETL Platform | 2 | Resume (Fabric) | Low | 5 | Never | Diagnostic Qs |
| 17. DSA | Arrays, Strings, Graphs | 4 | LeetCode Knight (700+) | High | 5 | Never | Light Review |

*(Levels: 0=Not Started, 1=Awareness, 2=Basic, 3=Working Knowledge, 4=Strong, 5=Interview Ready, 6=Production Ready)*

## Completed Topics

### SQL - Window Functions and CTEs
- **Status:** VALIDATED at Level 5 (Interview Ready)
- **Notes File:** SQL_WINDOW_FUNCTIONS_AND_CTES.md
- **Concepts Mastered:**
  - GROUP BY vs Window Functions (identity collapse vs identity preserved)
  - PARTITION BY (invisible fences without collapsing rows)
  - ORDER BY inside OVER() (ordering for ranking vs accumulation)
  - Frame Clause (ROWS BETWEEN X PRECEDING AND CURRENT ROW for rolling windows)
  - ROWS vs RANGE distinction
  - GROUP BY vs ORDER BY (standard SQL difference)
  - EXTRACT() for pulling date parts
  - ROW_NUMBER(), RANK(), DENSE_RANK() differences
  - LAG(), LEAD() for time-series comparisons
- **LeetCode Solved:**
  - 182 Duplicate Emails (Easy) - GROUP BY, HAVING
  - 183 Customers Who Never Order (Easy) - NOT IN with NULL trap, LEFT JOIN
  - 181 Employees Earning More Than Their Managers (Easy) - Self JOIN, Correlated Subquery
  - 176 Second Highest Salary (Medium) - MAX + Subquery, DENSE_RANK()
  - 184 Department Highest Salary (Medium) - DENSE_RANK(), PARTITION BY, JOIN
  - 185 Department Top Three Salaries (Hard) - DENSE_RANK(), PARTITION BY, CTE
  - 1321 Restaurant Growth (Medium) - ROWS BETWEEN frame clause, ROW_NUMBER trick

## Learning History

| Date | Topic | What I learned | Assessment | Remaining Gap |
| :--- | :--- | :--- | :--- | :--- |
| 2026-09-26 | Setup | Created Roadmap and Progress tracker based on resume | Pending Diagnostic | All |
| 2026-10-09 | SQL Window Functions and CTEs | PARTITION BY, ORDER BY in OVER(), Frame Clause, ROWS vs RANGE, GROUP BY vs ORDER BY, EXTRACT() | Strong via Q and A | Advanced SQL |
| 2026-10-16 | SQL LeetCode Easy and Medium | Solved LC 182, 183, 181, 176, 184. Multiple approaches per problem. | Interview ready | Harder patterns |
| 2026-10-20 | SQL LeetCode Hard | Solved LC 185 (Hard) and 1321 with frame clause. Production-quality SQL. | Level 5 validated | Advanced SQL |
