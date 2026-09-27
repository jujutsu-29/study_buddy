# Data Engineering Roadmap

This is the master learning roadmap, designed to achieve genuine, interview-ready, and production-ready strength for Data Engineer roles at large MNCs and high-growth startups.

*Target Levels: 5 = Interview Ready, 6 = Production Ready*
*Status: 🔴 Needs validation, 🟡 In Progress, 🟢 Validated*

## 1. SQL
**Target Level:** 6 (Production Ready)

### Fundamentals
| Topic | Priority | Current Level | Target | Interview | Practical | Status |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| SELECT, WHERE, GROUP BY, HAVING, ORDER BY | P0 | 4 | 6 | High | High | 🔴 |
| CASE, NULL handling, DISTINCT | P0 | 4 | 6 | High | High | 🔴 |

### Intermediate
| Topic | Priority | Current Level | Target | Interview | Practical | Status |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| JOINs | P0 | 4 | 6 | High | High | 🔴 |
| Subqueries, CTEs | P0 | 3 | 6 | High | High | 🔴 |
| Window functions | P0 | 3 | 6 | High | High | 🔴 |
| Correlated subqueries | P1 | 2 | 5 | Med | Med | 🔴 |
| Set operations, date/time | P1 | 3 | 5 | Med | High | 🔴 |

### Advanced
| Topic | Priority | Current Level | Target | Interview | Practical | Status |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Query execution, indexes, query plans | P0 | 2 | 5 | High | High | 🔴 |
| Partitioning, performance tuning | P0 | 2 | 6 | High | High | 🔴 |
| Materialized views | P1 | 2 | 5 | Med | Med | 🔴 |
| Transactions, isolation levels, locking, concurrency | P0 | 2 | 5 | High | Med | 🔴 |

### Data Engineering SQL
| Topic | Priority | Current Level | Target | Interview | Practical | Status |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Incremental loading, deduplication | P0 | 3 | 6 | High | High | 🔴 |
| SCD, upserts, CDC concepts | P0 | 2 | 6 | High | High | 🔴 |
| Data quality queries, reconciliation | P1 | 2 | 5 | High | High | 🔴 |
| Slowly changing dimensions | P0 | 2 | 5 | High | High | 🔴 |
| Analytical SQL patterns | P1 | 2 | 5 | Med | High | 🔴 |

## 2. Python for Data Engineering
**Target Level:** 6 (Production Ready)

### Fundamentals
*Priority P0:* Python fundamentals, collections, functions, exception handling, file handling.
*Priority P1:* Decorators, generators, iterators, context managers, typing, OOP, JSON, CSV, APIs.
*Priority P2:* Dataclasses, multiprocessing, threading, async basics, logging, testing, packaging, virtual environments, dependency management.

### Data-Engineering-Specific Python
*Priority P0:* pandas, database connectivity, API ingestion, batch processing, error handling, retries.
*Priority P1:* PyArrow, boto3, configuration management, structured logging.

## 3. Data Modeling
**Target Level:** 5 (Interview Ready)

*Priority P0:* OLTP vs OLAP, normalization, denormalization, fact tables, dimension tables, star schema, surrogate/natural keys, grain, SCD Type 1/2.
*Priority P1:* Snowflake schema, SCD Type 3, dimensional modeling, wide vs narrow tables.
*Priority P2:* Data vault basics, event modeling.

## 4. PySpark / Spark
**Target Level:** 6 (Production Ready)

### Spark Fundamentals
*Priority P0:* Architecture, Driver, Executors, Cluster manager, Jobs, Stages, Tasks, transformations, actions, lazy evaluation.

### DataFrame API
*Priority P0:* select, filter, withColumn, groupBy, aggregations, joins, window functions.
*Priority P1:* UDFs, built-in functions, explode, pivot, repartition, coalesce.

### Spark Performance
*Priority P0:* partitioning, shuffle, broadcast joins, skew, caching, small file problem.
*Priority P1:* persistence, serialization, AQE, predicate pushdown, partition pruning, file sizing.

### Advanced Spark
*Priority P1:* Execution plans, Catalyst optimizer, Tungsten, shuffle mechanics, memory management, executor failures, skew mitigation, Spark debugging.

## 5. Storage & File Formats
**Target Level:** 5 (Interview Ready)

*Priority P0:* CSV, JSON, Parquet. Row vs column storage, compression, partitioning.
*Priority P1:* Avro, ORC. Schema evolution, predicate pushdown, file sizes, small files, metadata.

## 6. Data Lakes / Lakehouse
**Target Level:** 6 (Production Ready)

*Priority P0:* Data Lake, Data Warehouse, Lakehouse, Medallion Architecture (Bronze/Silver/Gold), Delta Lake, ACID transactions.
*Priority P1:* Schema enforcement, schema evolution, time travel, merge/upsert, compaction, optimization, partitioning.
*Priority P2:* Governance, integration with Fabric/Databricks.

## 7. ETL / ELT & Data Pipelines
**Target Level:** 6 (Production Ready)

*Priority P0:* Batch pipelines, incremental pipelines, full loads, idempotency, retries, dependency management.
*Priority P1:* Streaming pipelines, CDC, checkpoints, failure recovery, backfills, data validation, observability.
*Priority P2:* Reprocessing, reconciliation, lineage.

## 8. Orchestration
**Target Level:** 5 (Interview Ready)

*Priority P0:* DAG concepts, dependencies, task failures, scheduling, retries.
*Priority P1:* Airflow (specifically), sensors, idempotency, monitoring.
*Priority P2:* SLAs, backfills.

## 9. Streaming
**Target Level:** 4 (Working Knowledge - unless job demands higher)

*Priority P1:* Batch vs streaming, Kafka, topics, partitions, producers, consumer groups.
*Priority P2:* Offsets, delivery semantics (at-least/most/exactly once), event/processing time, Spark Structured Streaming.
*Priority P3:* Watermarking, windowing, late-arriving data.

## 10. Cloud Data Engineering
**Target Level:** 5 (Interview Ready - focused services)

### AWS
*Priority P0:* S3, IAM.
*Priority P1:* Lambda, Glue, Athena.
*Priority P2:* Redshift, EMR, CloudWatch, EventBridge, Kinesis, Secrets Manager.

### Azure
*Priority P0:* Microsoft Fabric, OneLake.
*Priority P1:* ADLS, Azure Data Factory, Databricks, Entra ID / App Registration.
*Priority P2:* Synapse, Azure Functions, Key Vault, monitoring.

## 11. Databases
**Target Level:** 5 (Interview Ready)

*Priority P0:* PostgreSQL, transactions, ACID, normalization.
*Priority P1:* Indexes (B-tree), query planning, isolation levels, locks.
*Priority P2:* Deadlocks, partitioning, replication, connection pooling.

## 12. Data Warehousing
**Target Level:** 5 (Interview Ready)

*Priority P0:* OLTP vs OLAP, warehouse architecture, dimensions, facts, star schema, ETL vs ELT.
*Priority P1:* Slowly changing dimensions, query optimization.
*Priority P2:* Partitioning, clustering, incremental models. (Snowflake/BigQuery/Redshift architecture basics).

## 13. Data Quality
**Target Level:** 5 (Interview Ready)

*Priority P0:* Completeness, uniqueness, validity, consistency, accuracy.
*Priority P1:* Freshness, referential integrity, schema validation, pipeline checks.
*Priority P2:* Data contracts, expectations, reconciliation, anomaly detection.

## 14. Data Governance
**Target Level:** 4 (Working Knowledge)

*Priority P1:* Data lineage, metadata, PII, access control, RBAC.
*Priority P2:* Data catalog, data ownership, masking, encryption, auditing, compliance basics.

## 15. DevOps for Data Engineers
**Target Level:** 4 (Working Knowledge)

*Priority P0:* Git, GitHub, branching, PRs, CI/CD, Docker.
*Priority P1:* Environment management, secrets, testing.
*Priority P2:* Deployment, infrastructure basics.

## 16. System Design for Data Engineers
**Target Level:** 5 (Interview Ready)

*Priority P0:* Large-scale batch pipeline, ETL platform, Lakehouse design, requirements, scale, ingestion, storage.
*Priority P1:* Analytics platform, CDC pipeline, real-time recommendation pipeline, processing, orchestration, cost, trade-offs.
*Priority P2:* Clickstream pipeline, observability, security.

## 17. DSA
**Target Level:** 5 (Interview Ready)

*Priority P0:* Hash maps, strings, arrays. (Validation only, given 700+ LeetCode).
*Priority P1:* Trees, graphs, binary search.
*Priority P2:* Stacks, queues, heaps, recursion, DP.
