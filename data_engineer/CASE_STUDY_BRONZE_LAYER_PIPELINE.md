# Case Study: Bronze Layer Incremental Ingestion Pipeline
## HummingBird Web Solutions — Microsoft Fabric Migration Project

---

## 1. Project Context (The "Why")

**The Problem:** Migrate 2.5 TB of enterprise data spanning 4,660 SQL Server tables and 1.6M+ files from an on-premise SQL Server (database: `KineticHUM`) to Microsoft Fabric OneLake using a Medallion Architecture (Bronze/Silver/Gold).

**The Constraint:** This migration had to run daily as an incremental pipeline (not a one-time migration), keeping the Fabric lakehouse in sync with the live SQL Server source. The SLA was a 24-hour window.

**The Bottleneck Discovered:** The original watermark-based pipeline checked each of the 4,660 tables individually for changes on every run. This took 8 hours — still within the SLA but unsustainable and risky as data grows.

**The Solution Built:** A two-phase change detection system:
1. **Phase 1 (Table-level pre-filter):** Query `sys.dm_db_index_usage_stats` on SQL Server to identify ONLY tables with write activity since the last run. Skip everything else entirely.
2. **Phase 2 (Row-level watermark):** For the filtered subset of changed tables only, do the traditional watermark comparison and copy.

**Result:** Pipeline runtime dropped from ~8 hours to ~30 minutes — a **16x improvement** — well within the 24-hour SLA with significant headroom.

---

## 2. Architecture Overview

```
SQL Server (On-Prem: KineticHUM)
        │
        │ Phase 1: sys.dm_db_index_usage_stats (which tables changed?)
        ▼
Lookup_ChangedTables ──[fail]──► Alert_SnapshotFailed (email)
        │
        │ [success] — dynamically builds UNION ALL SQL of changed tables
        ▼
LoadConfig (etl.LoadConfig + etl.Watermark JOIN)
  Filters to: IsEnabled=1 AND (never run OR changed OR server restarted)
        │
        ▼
ForEachLoadConfig (parallel, batchCount=20)
        │
        ├── Get_LastSuccessfulWatermark  (reads etl.Watermark)
        ├── Get_CurrentMaxWatermark      (reads MAX watermark from source table)
        ├── Insert_LoadRun_Start         (audit: status = 'Running')
        ├── Copy_SourceToDestination     (SQL Server → Fabric Bronze Lakehouse)
        │       ├── [success] ──► Wait (jitter) ──► Update_Watermark ──► Update_LoadRun_Success
        │       └── [failure] ──► Wait (jitter) ──► Insert_CopyFailure_ErrorLog ──► Update_LoadRun_Failure
        │
        └── [ForEach fails] ──► ErrorTrigger (email)
```

---

## 3. Step-by-Step Technical Breakdown

### Step 1: Lookup_ChangedTables

**What it does:** Queries SQL Server's Dynamic Management View (DMV) `sys.dm_db_index_usage_stats` to find tables that had write activity since the pipeline last ran.

**The exact SQL query used:**
```sql
WITH t AS (
    SELECT OBJECT_SCHEMA_NAME(s.object_id) AS SchemaName,
           OBJECT_NAME(s.object_id)        AS TableName,
           DATEADD(SECOND, DATEDIFF(SECOND, SYSDATETIME(), SYSUTCDATETIME()),
                   MAX(s.last_user_update)) AS LastUpd
    FROM sys.dm_db_index_usage_stats s
    WHERE s.database_id = DB_ID()
    GROUP BY s.object_id
    HAVING MAX(s.last_user_update) IS NOT NULL
)
SELECT
    CONVERT(VARCHAR(30),
        (SELECT DATEADD(SECOND, DATEDIFF(SECOND, SYSDATETIME(), SYSUTCDATETIME()), sqlserver_start_time)
         FROM sys.dm_os_sys_info), 126) AS ServerStartTimeUtc,
    COALESCE(CONVERT(VARCHAR(30), MIN(LastUpd), 126), '1900-01-01T00:00:00') AS MinLastUpdateUtc,
    COUNT(*) AS TableCount,
    COALESCE(
        STRING_AGG(CAST(
            'SELECT ''' + SchemaName + ''' AS SourceSchema, ''' + TableName
            + ''' AS SourceTable, CONVERT(DATETIME2(6),''' + CONVERT(VARCHAR(30), LastUpd, 126)
            + ''') AS LastUserUpdateUtc'
            AS NVARCHAR(MAX)), ' UNION ALL '),
        'SELECT ''__NONE__'' AS SourceSchema, ...'
    ) AS ChangedTablesSql
FROM t
```

**Key outputs from this query:**
- `ServerStartTimeUtc` — When SQL Server last started (critical for detecting restarts)
- `MinLastUpdateUtc` — Earliest change detected across all tables (used as a safety net filter)
- `ChangedTablesSql` — A dynamically built `UNION ALL` SQL string listing changed tables

**Why `DATEADD(SECOND, DATEDIFF(SECOND, SYSDATETIME(), SYSUTCDATETIME()), ...)` ?**
SQL Server stores `last_user_update` in local server time. This expression converts it to UTC by calculating the offset between local time and UTC time at the moment of the query. Fabric operates in UTC, so all timestamps must be normalized.

**What if no tables changed?**
The `COALESCE(..., 'SELECT ''__NONE__'' ...')` fallback returns a sentinel row with `SourceTable = '__NONE__'`. Downstream, the JOIN on LoadConfig will produce zero matching rows, and the ForEach loop will have nothing to iterate — pipeline exits cleanly without error.

---

### Step 2: Alert_SnapshotFailed

Fires only if Step 1 fails. Sends an Office 365 email with likely failure causes pre-diagnosed in the body:
- On-premises data gateway offline
- SQL Server unreachable
- Missing `VIEW SERVER STATE` or `VIEW SERVER PERFORMANCE STATE` permission for the gateway login

**Why these specific causes?** `sys.dm_db_index_usage_stats` requires `VIEW SERVER STATE` permission. Without it, the query throws a permission error, not a timeout.

---

### Step 3: LoadConfig

**What it does:** Fetches the metadata configuration of all enabled tables and determines which ones actually need to be processed this run.

**The `etl.LoadConfig` table** (stored in Fabric Data Warehouse) is the metadata driver. It contains:
- `ConfigID`, `SourceSchema`, `SourceTable`
- `IsEnabled` — flag to include/exclude tables
- `LoadStrategy` — `'FullReload'` or incremental
- `WatermarkColumn` — name of the column to use as watermark
- `WatermarkType` — `'DATETIME'` or `'ROWVERSION'`

**The filtering logic — a table is included IF ANY of these are true:**
```sql
WHERE c.IsEnabled = 1
  AND (
        w.LastSuccessfulRunTS IS NULL                                    -- Never run before
     OR c.LoadStrategy = 'FullReload'                                    -- Always full reload
     OR CONVERT(DATETIME2(6), '<ServerStartTimeUtc>') > w.LastSuccessfulRunTS  -- Server restarted!
     OR CONVERT(DATETIME2(6), '<MinLastUpdateUtc>') > w.LastSuccessfulRunTS   -- Safety net: something changed
     OR d.LastUserUpdateUtc > w.LastSuccessfulRunTS                      -- This specific table changed
      )
```

**Why the server restart check?** `sys.dm_db_index_usage_stats` is an **in-memory** DMV. When SQL Server restarts, all data in it is wiped. If the server restarted after the last successful run, we cannot trust the DMV to have caught all changes — so all tables must be re-evaluated.

**Metadata-Driven Design:** The entire pipeline is config-driven. To add a new table to the migration, you INSERT a row into `etl.LoadConfig`. No pipeline code changes needed. This is a key engineering best practice.

---

### Step 4: ForEachLoadConfig (Parallel Execution)

Iterates over all tables returned by LoadConfig in **parallel batches of 20** (`isSequential: false, batchCount: 20`).

Each iteration processes one table through the following sub-steps:

#### 4a: Get_LastSuccessfulWatermark
```sql
SELECT COALESCE(MAX(LastWatermarkValue), 'INITIAL_LOAD') AS LastWatermarkValue 
FROM etl.Watermark WHERE ConfigID = <configId>
```
If the table has never been loaded before, returns the sentinel value `'INITIAL_LOAD'`.

#### 4b: Get_CurrentMaxWatermark
Reads the CURRENT highest watermark value directly from the source SQL Server table.

Handles **two watermark column types:**

**DATETIME type:**
```sql
SELECT COALESCE(CONVERT(VARCHAR(100), MAX(updated_at), 121), '1900-01-01 00:00:00') AS NewWatermark
FROM schema.TableName
```

**ROWVERSION / BINARY type** (SQL Server's built-in monotonic binary counter):
```sql
SELECT COALESCE(sys.fn_varbintohexstr(CAST(MAX(row_version_col) AS VARBINARY(8))), '0x0000000000000000') AS NewWatermark
FROM schema.TableName
```
`sys.fn_varbintohexstr` converts binary to a hex string like `'0x000000000001A3F2'` which can be stored and compared as a string.

**Why read MAX watermark BEFORE the copy?**
This is the idempotency mechanism. By capturing `CurrentMax` before copying, the copy query uses `WHERE watermark > LastWatermark AND watermark <= CurrentMax`. Any data that arrives DURING the pipeline run (with a watermark value higher than `CurrentMax`) will be picked up in the NEXT run — not double-counted now.

#### 4c: Insert_LoadRun_Start
```sql
INSERT INTO etl.LoadRun (RunID, ConfigID, StartTime, Status)
VALUES ('<pipeline_run_id>', <configId>, CURRENT_TIMESTAMP, 'Running')
```
Audit trail begins. Retry: 5 times.

#### 4d: Copy_SourceToDestination (The Core Copy)

**Source query logic (simplified):**
```
IF FullReload:
    SELECT * FROM schema.table

ELSE IF INITIAL_LOAD (first time ever):
    SELECT * FROM schema.table

ELSE IF WatermarkType = DATETIME:
    SELECT * FROM schema.table
    WHERE watermark_col > '<LastWatermark>'
    AND watermark_col <= '<CurrentMax>'

ELSE (ROWVERSION/BINARY):
    SELECT * FROM schema.table
    WHERE watermark_col > TRY_CONVERT(VARBINARY(8), '<LastWatermark>', 1)
    AND watermark_col <= TRY_CONVERT(VARBINARY(8), '<CurrentMax>', 1)
```

**Sink behavior:**
- `FullReload` → `tableActionOption: Overwrite` (deletes and rewrites the Bronze table)
- Incremental → `tableActionOption: Append` (appends new/changed rows)

Retry: 3 times with 30-second intervals.

#### 4e: Wait_ForCopySuccess / Wait_ForCopyFailure (Jitter)
```
waitTimeInSeconds = mod(ConfigID, 15) + 2
```
Each table waits between 2 and 16 seconds based on its `ConfigID`. This is **jitter** — deliberately staggering write operations across 20 parallel threads to prevent the "thundering herd" problem where all 20 threads simultaneously try to write to `etl.Watermark` and `etl.LoadRun`, causing lock contention and failures.

#### 4f: Update_Watermark (UPSERT pattern)
```sql
IF EXISTS (SELECT 1 FROM etl.Watermark WHERE ConfigID = X)
    UPDATE etl.Watermark SET LastWatermarkValue = '...', LastSuccessfulRunTS = '...' WHERE ConfigID = X
ELSE
    INSERT INTO etl.Watermark (ConfigID, LastWatermarkValue, ...) VALUES (...)
```
Watermark is ONLY updated after a successful copy. If the copy fails, the watermark stays at the last successful value — guaranteeing the next run will re-attempt the failed rows.

#### 4g: Update_LoadRun_Success
```sql
UPDATE etl.LoadRun SET EndTime = CURRENT_TIMESTAMP, Status = 'Success'
WHERE RunID = '<pipeline_run_id>' AND ConfigID = X
```

#### On failure path:
- `Insert_CopyFailure_ErrorLog` — logs the exact copy error message into `etl.ErrorLog`
- `Update_LoadRun_Failure` — marks audit record as 'Failed'
- `Insert_WatermarkLookup_ErrorLog` — logs watermark read errors separately

---

## 4. Key Engineering Patterns Used

### 4.1 Two-Phase Change Detection
| Phase | Mechanism | Scope |
|:---|:---|:---|
| Phase 1 | `sys.dm_db_index_usage_stats` | Table level — "did anything touch this table?" |
| Phase 2 | Watermark comparison | Row level — "which rows are new/changed?" |

Phase 1 alone cut the number of tables needing Phase 2 from 4,660 to only the tables that actually changed in the last 24 hours. In a typical day, this might be 200-300 tables out of 4,660.

### 4.2 Metadata-Driven Architecture
All table configurations live in `etl.LoadConfig`. Adding a new table = INSERT one row. No pipeline code changes. This is the industry-standard pattern for scalable DE pipelines.

### 4.3 Idempotency
The `WHERE watermark > last AND watermark <= current_max` bounded window ensures that running the pipeline twice with the same watermarks produces the same result — no duplicates, no missed data. This is a critical property for production pipelines.

### 4.4 Jitter (Thundering Herd Prevention)
`mod(ConfigID, 15) + 2` seconds of random wait before metadata writes. Prevents 20 parallel threads from hammering the same table simultaneously.

### 4.5 Dual Watermark Type Support
- **DATETIME** — standard for tables with `updated_at` / `modified_date` columns
- **ROWVERSION** — SQL Server's native binary monotonic counter, more reliable than datetime (unaffected by clock skew, always strictly increasing)

### 4.6 Observability & Error Handling
- `etl.LoadRun` — audit table, one row per table per run, tracks Start/End time and Status
- `etl.ErrorLog` — logs error messages with RunID and ConfigID for debugging
- Office 365 email alerts at 3 levels: DMV failure, config failure, ForEach failure

---

## 5. Limitations of `sys.dm_db_index_usage_stats`

This is the most likely follow-up question an interviewer will ask.

| Limitation | Impact | How It Was Handled |
|:---|:---|:---|
| In-memory only, wiped on SQL Server restart | Could miss changes if server restarts between runs | `ServerStartTimeUtc > LastSuccessfulRunTS` check forces full re-evaluation after restart |
| Only tracks index-related write operations | Tables with NO indexes might not appear | Watermark column on those tables still catches row-level changes |
| No row-level granularity | Can't tell HOW MANY rows changed, just that SOMETHING changed | Watermark comparison handles row selection |
| Aggregated since last restart | Can't distinguish changes from 2 hours ago vs 22 hours ago without watermark | Watermark value gives precise row-level boundary |

---

## 6. Your Real-World Example for Interviews

**The exact DMV used:** `sys.dm_db_index_usage_stats`

**Required SQL Server permission:** `VIEW SERVER STATE` or `VIEW SERVER PERFORMANCE STATE`

**STAR Story:**
- **Situation:** Daily incremental pipeline across 4,660 SQL Server tables. Original watermark-only approach took 8 hours per run.
- **Task:** Reduce runtime to reliably fit within the 24-hour SLA with headroom for data growth.
- **Action:** Added a pre-filter layer using `sys.dm_db_index_usage_stats` to identify only tables with write activity. Only those tables proceeded to watermark comparison and actual data copy. Also handled edge cases: server restarts (DMV wipe) detected via `sys.dm_os_sys_info.sqlserver_start_time`, dual watermark types (DATETIME + ROWVERSION), jitter to prevent write contention across 20 parallel threads.
- **Result:** Runtime reduced from ~8 hours to ~30 minutes — **16x improvement** — within a 24-hour SLA.

---

## 7. Interview Questions & Answers

### Architecture
**Q1: Walk me through your pipeline architecture at HummingBird.**
*A: (Use Section 2 diagram above. Hit: metadata-driven, two-phase change detection, parallel processing, idempotency, full observability)*

**Q2: What is a metadata-driven pipeline and why did you use that pattern?**
*A: Instead of hardcoding table names into the pipeline, all table configurations are stored in an `etl.LoadConfig` table. The pipeline reads this config at runtime. To add or disable a table, you change a row in the config table — no pipeline code changes, no redeployment. This makes the pipeline scalable to thousands of tables and maintainable without engineering intervention for routine onboarding.*

**Q3: Why did you use Microsoft Fabric instead of a traditional ETL tool?**
*A: Fabric provides a unified platform — Lakehouse, Data Warehouse, Pipelines, Notebooks — in one workspace. It eliminated the need for separate orchestration and storage layers. For our use case (on-prem SQL Server to cloud lakehouse), Fabric's Data Factory pipelines with the on-premises gateway gave us direct connectivity without additional infrastructure.*

---

### Change Detection
**Q4: How did you detect which tables changed between runs?**
*A: Two-phase approach. Phase 1: query `sys.dm_db_index_usage_stats` on SQL Server — a DMV that tracks the last time each table's index was updated due to user writes. This gives a table-level signal of activity. Phase 2: for tables that passed Phase 1, do traditional watermark comparison (MAX of SysRevId or date column) to get exact changed rows.*

**Q5: What are the limitations of `sys.dm_db_index_usage_stats`?**
*A: It's in-memory — data is wiped when SQL Server restarts. To handle this, I also capture `sys.dm_os_sys_info.sqlserver_start_time` and if the server restarted after the last successful pipeline run, I bypass the DMV filter and re-evaluate all tables. It also only captures index activity, not heap table writes, but all our tables had indexes on the watermark columns.*

**Q6: Why capture the MAX watermark BEFORE copying, not after?**
*A: Idempotency. By reading `CurrentMax` before the copy starts, the copy query uses a bounded window: `WHERE watermark > LastValue AND watermark <= CurrentMax`. Any new rows that arrive DURING the copy (with watermark > CurrentMax) are excluded from this run and picked up next run. If I read the max AFTER the copy, I might include rows that arrived mid-copy but miss rows that arrived at the exact timestamp boundary.*

---

### Reliability & Edge Cases
**Q7: What happens if the pipeline fails halfway through — say, 2,000 of 4,660 tables complete successfully, then the pipeline crashes?**
*A: Each table's watermark is updated INDEPENDENTLY after its own successful copy. The `etl.Watermark` table stores per-table progress. On the next run, LoadConfig reads the latest watermark for each table — the 2,000 completed tables will have updated watermarks and will likely be filtered out (no new changes since last successful run). The 2,660 failed tables will either have their old watermarks (safe to re-run) or NULL (initial load again). No data loss, no double-counting.*

**Q8: How did you prevent duplicate data from being loaded?**
*A: The bounded watermark window (`> last AND <= current_max`) combined with updating the watermark ONLY on success ensures each row is loaded exactly once across successful runs. On failure and retry, the same watermark window is re-run, which is safe because Bronze layer uses Append mode — however, this means Bronze can have duplicates from retries. Silver layer deduplication (using SysRevId or row hash) handles this before Gold.*

**Q9: What is the thundering herd problem and how did you solve it?**
*A: With 20 parallel threads all completing around the same time, they'd all try to write to `etl.Watermark` and `etl.LoadRun` simultaneously, causing lock contention and failures on those writes. I introduced jitter: each thread waits `mod(ConfigID, 15) + 2` seconds — between 2 and 16 seconds — before writing metadata. Since ConfigIDs are distributed, threads stagger their writes naturally.*

---

### Scale & Design
**Q10: How would you scale this to 50,000 tables?**
*A: Increase `batchCount` on the ForEach (currently 20). But the bigger bottleneck would be the `LoadConfig` query generating a 50,000-row UNION ALL string, which has string size limits. I'd partition the config table into groups (by schema or domain) and run multiple pipeline instances in parallel, each handling a subset. Alternatively, move to an event-driven architecture using SQL Server CDC (Debezium) to push change events to a queue, eliminating the polling model entirely.*

**Q11: Why not use CDC (Change Data Capture) from the start?**
*A: The on-premise SQL Server instance was a legacy enterprise system where enabling CDC required DBA approval and had a performance overhead concern (CDC writes to the transaction log and creates additional I/O). The DMV-based approach was non-invasive — only required `VIEW SERVER STATE` permission, no schema changes, no server configuration changes — making it faster to approve and deploy in an enterprise environment.*

---

## 8. Concepts This Pipeline Demonstrates (For Interviewers)

| Concept | Where in Pipeline |
|:---|:---|
| Incremental Load | Copy with watermark-bounded WHERE clause |
| Watermark Pattern | `etl.Watermark` table, Get_LastSuccessfulWatermark, Get_CurrentMaxWatermark |
| Metadata-Driven Pipeline | `etl.LoadConfig` drives all table processing |
| Idempotency | Bounded watermark window (> last AND <= current_max) |
| Parallel Processing | ForEach batchCount=20 |
| Jitter / Thundering Herd Prevention | `mod(ConfigID, 15) + 2` second wait |
| Audit Trail / Observability | `etl.LoadRun`, `etl.ErrorLog` |
| Alerting | Office365Email on 3 failure levels |
| CDC-lite | `sys.dm_db_index_usage_stats` as table-level change signal |
| Dual Watermark Types | DATETIME + ROWVERSION/BINARY handling |
| Error Handling | Per-table error isolation, global failure fallback |
| Retry Logic | Copy retries 3x, metadata writes retry 5x |
| Full vs Incremental | `LoadStrategy` per table: FullReload or incremental |

---

## 9. Blogs & Resources to Reference

- [Microsoft Docs: sys.dm_db_index_usage_stats](https://learn.microsoft.com/en-us/sql/relational-databases/system-dynamic-management-views/sys-dm-db-index-usage-stats-transact-sql)
- [Microsoft Docs: Incremental Copy with Watermark — Azure Data Factory](https://learn.microsoft.com/en-us/azure/data-factory/tutorial-incremental-copy-overview)
- [Microsoft Fabric Documentation: Lakehouse](https://learn.microsoft.com/en-us/fabric/data-engineering/lakehouse-overview)
- [Medallion Architecture — Databricks](https://www.databricks.com/glossary/medallion-architecture)
