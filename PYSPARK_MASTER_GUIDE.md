# PySpark Master Study Guide

This document is your ultimate, interview-ready reference for PySpark. It will grow as you learn. It contains in-depth definitions, real-life engineering scenarios, frequently asked interview questions, and external resources.

--- 

## Module 1: Spark Core Architecture

### 1. In-Depth Definitions
Spark is a distributed computing engine designed to process massive datasets in parallel across a cluster of computers. 

* **The Driver:** The master node that hosts the SparkSession/SparkContext. It parses your code, builds the logical and physical execution plans, schedules tasks, and requests resources from the Cluster Manager. It does *not* do heavy data processing.
* **The Executors:** The worker nodes. They are responsible for executing the tasks assigned by the Driver. They read/write data to storage and keep intermediate data in memory (RAM).
* **The Cluster Manager:** The resource negotiator (YARN, Mesos, Kubernetes, Standalone). It allocates physical resources (CPU, RAM) to the Spark application.
* **Partitions:** Spark splits large datasets into smaller chunks called partitions. A partition is the fundamental unit of parallelism. One CPU core processes one partition at a time.

### 2. Real-Life Scenario
**Scenario:** You are processing 2.5 TB of raw transaction logs on Microsoft Fabric.
* **The Problem:** A single machine with 32GB of RAM will crash instantly trying to open this file.
* **Spark's Solution:** When you run `spark.read.parquet()`, the Driver asks the Cluster Manager for, say, 20 Executors. The Driver then looks at the 2.5 TB data on Azure OneLake, splits it logically into thousands of partitions (e.g., 128 MB each). The Driver assigns tasks to the 20 Executors. The Executors read the partitions in parallel, process the data, and write the Silver layer back to storage.

### 3. Interview Questions

* **Q: Explain the architecture of Apache Spark. What is the role of the Driver and Executors?**
  * *Companies:* Amazon, Google, Meta, Databricks.
  * *Answer:* The Driver acts as the orchestrator, holding the `main()` method, building execution plans, and scheduling tasks. Executors are worker nodes that execute these tasks and store data in memory.
* **Q: What happens if you call `.collect()` on a 1 TB DataFrame?**
  * *Companies:* Uber, Netflix, Capital One.
  * *Answer:* The `.collect()` action forces all Executors to send their data back to the single Driver node. Since the Driver's memory is vastly smaller than 1 TB, the application will crash with an Out Of Memory (OOM) error.
* **Q: How does Spark achieve parallelism?**
  * *Companies:* Amazon, Microsoft.
  * *Answer:* By splitting data into logical chunks called partitions. Each partition can be processed independently by a single CPU thread (core) on an Executor.

### 4. Important Blogs & Resources
* [Databricks: A Tale of Three Apache Spark APIs (RDDs vs DataFrames and Datasets)](https://databricks.com/blog/2016/07/14/a-tale-of-three-apache-spark-apis-rdds-dataframes-and-datasets.html)
* [Spark Official Documentation: Cluster Mode Overview](https://spark.apache.org/docs/latest/cluster-overview.html)

---

## Module 2: Lazy Evaluation, Transformations & Actions

### 1. In-Depth Definitions
* **DataFrames:** An immutable distributed collection of data organized into named columns. Conceptually equivalent to a table in a relational database or a data frame in R/Python, but optimized for big data processing under the hood.
* **Transformations:** Operations that create a *new* DataFrame from an existing one (e.g., `filter()`, `select()`, `groupBy()`). They are **lazy**—they do not execute immediately.
* **Actions:** Operations that trigger the execution of the DAG and return a result to the Driver or write to storage (e.g., `count()`, `show()`, `write()`).
* **Narrow Transformations:** Transformations where each input partition contributes to only one output partition (e.g., `filter`). No data needs to be moved across the network.
* **Wide Transformations:** Transformations where input partitions contribute to multiple output partitions (e.g., `groupBy`, `join`). This requires a **Shuffle**—moving data across the network between executors—which is an expensive operation.
* **DAG (Directed Acyclic Graph):** The logical execution plan Spark builds when you chain transformations. It is a graph of the operations Spark needs to perform. 

### 2. Real-Life Scenario
**Scenario:** You write an ETL job that reads 1 TB of clickstream data, extracts the "India" region clicks, joins it with a user table, and writes to Delta Lake.
* **The Problem with Eager Evaluation:** If Spark executed line by line, it would read the whole 1 TB into memory, then filter it. 
* **Spark's Solution (Lazy Evaluation & DAG):** Spark waits until the `write` (Action) is called. It looks at the DAG, realizes you only want "India" data, and pushes that filter down to the storage layer (Predicate Pushdown). It only reads the necessary subset of data from disk, drastically saving time and compute resources.

### 3. Interview Questions

* **Q: What is the difference between a Transformation and an Action in Spark?**
  * *Companies:* Apple, Amazon, Capital One.
  * *Answer:* Transformations are lazy operations that build the execution DAG and return a new DataFrame. Actions trigger the actual execution of the DAG to compute a result or write data.
* **Q: What is a Shuffle in Spark, and which operations cause it?**
  * *Companies:* Meta, Netflix, Uber.
  * *Answer:* A shuffle is the redistribution of data across the cluster (network I/O). It is caused by Wide Transformations like `groupBy`, `join`, `distinct`, and `orderBy`. It is the most expensive operation in Spark and the primary target for performance tuning.
* **Q: Explain Lazy Evaluation in Spark and its benefits.**
  * *Companies:* Google, Databricks.
  * *Answer:* Spark does not execute transformations immediately; it builds a logical plan (DAG). The benefit is optimization: Spark can look at the entire chain of operations when an action is called and optimize the execution plan (e.g., skipping unnecessary data reads, combining filters).

### 4. Important Blogs & Resources
* [Databricks: Understanding Spark UI](https://databricks.com/blog/2015/06/22/understanding-your-spark-application-through-ui.html)

---

## Module 4: Spark Joins & Shuffles

### 1. In-Depth Definitions
* **Sort Merge Join (SMJ):** The default join strategy in Spark for large datasets. It involves three steps: 
  1. **Shuffle:** Move data across the network so records with the same join keys are on the same executor. 
  2. **Sort:** Sort the data on each executor by the join key. 
  3. **Merge:** Iterate through both sorted datasets and join matching rows.
* **Broadcast Hash Join (BHJ):** An optimized join strategy used when one table is very small. The Driver broadcasts a full copy of the small table to every Executor's RAM. The executors then perform a Hash lookup (no sorting required) as they read the large table. **It avoids a network shuffle entirely.**
* **Join Hints:** Instructions you pass to the Spark Catalyst Optimizer to force it to use a specific join strategy (e.g., forcing a Broadcast join).

### 2. Real-Life Scenario
**Scenario:** You are joining a 5 TB `web_traffic` fact table with a 50 MB `country_codes` dimension table.
* **The Problem with SMJ:** If Spark defaults to SMJ, it will shuffle the massive 5 TB table across the network, taking hours and consuming massive network I/O.
* **Spark's Solution (BHJ):** Spark sees the `country_codes` table is under its threshold (default 10MB, but configurable). It broadcasts the 50 MB to all executors. The 5 TB table stays exactly where it is. The join happens in-memory instantly, cutting a 3-hour job down to 10 minutes.

### 3. Interview Questions

* **Q: You are joining a 10 GB table and a 5 TB table. You decide to force a Broadcast Hash Join. What happens?**
  * *Companies:* Meta, Amazon.
  * *Answer:* The application will crash with an Out of Memory (OOM) error. The Driver has to pull the 10 GB table into its own memory before broadcasting it, which will likely crash the Driver. Even if the Driver survives, sending 10 GB to the RAM of every single Executor will crash the Executors.
* **Q: Why does Sort Merge Join sort the data before merging?**
  * *Companies:* Databricks, Snowflake.
  * *Answer:* Once data is sorted, merging is an $O(N)$ operation. The executor only needs to scan through the data once, moving pointers down the lists. If it wasn't sorted, it would require a nested loop ($O(N^2)$), which is impossibly slow for big data.
* **Q: How can you eliminate Shuffles in PySpark?**
  * *Companies:* Netflix, Apple.
  * *Answer:* By using Broadcast Hash Joins for dimension tables, or by ensuring both DataFrames are already bucketed/partitioned by the exact same join key before the join (co-located data).

---

---

## Module 3: The Execution Hierarchy (Jobs, Stages, Tasks)

### 1. In-Depth Definitions
* **Job:** The highest element in Spark's execution hierarchy. A Job is created the moment you trigger an **Action** (like `.show()`, `.write()`, `.count()`).
* **Stage:** A Job is divided into Stages. A Stage is a phase of execution. Spark groups as many Narrow Transformations as possible into a single stage (pipelining). The boundary of a stage is always a **Shuffle** (caused by a Wide Transformation). When a shuffle occurs, the current stage ends, data is moved across the network, and a new stage begins.
* **Task:** A Stage is divided into Tasks. A Task is the smallest unit of work in Spark. It represents one CPU core on an Executor processing exactly **one Partition** of data.

### 2. Real-Life Scenario
**Scenario:** You write a script to read a 6.4 GB file (which Spark splits into 50 partitions of 128 MB each), filter out invalid rows, group by user ID, and write to a database.
* **The Execution:** 
  1. The `.write()` creates **1 Job**.
  2. The `groupBy` (Wide Transformation) splits the job into **2 Stages** (Stage 1: Read & Filter, Stage 2: Group & Write).
  3. In Stage 1, because there are 50 partitions of data, Spark launches **50 Tasks** across the cluster. Each task reads 128 MB, filters it, and prepares it for the shuffle.

### 3. Interview Questions

* **Q: How does Spark determine the number of Tasks for a particular Stage?**
  * *Companies:* Amazon, Meta.
  * *Answer:* The number of tasks is strictly equal to the number of partitions in the DataFrame at that specific stage. If the DataFrame has 200 partitions, Spark will launch 200 tasks.
* **Q: If I have a PySpark script with 3 `.write()` commands and 2 `.count()` commands, how many Jobs will run?**
  * *Companies:* Microsoft, Capital One.
  * *Answer:* 5 Jobs. Every single Action triggers a new Job.
* **Q: Why are Stages necessary? Why can't Spark just run everything in one go?**
  * *Companies:* Databricks, Uber.
  * *Answer:* Stages are necessary because of Shuffles (Wide Transformations). A Wide Transformation requires data from multiple partitions to be aggregated (e.g., grouping all "Math" students together). An Executor cannot calculate the final answer until *all* other Executors have finished their initial work and sent the relevant data over the network. Therefore, the execution must pause (ending the stage) to wait for the network transfer to complete.

---

## Module 4: Spark Joins & Shuffles

### 1. In-Depth Definitions
* **Sort Merge Join (SMJ):** The default join strategy in Spark for large datasets. It involves three steps: 
  1. **Shuffle:** Move data across the network so records with the same join keys are on the same executor. 
  2. **Sort:** Sort the data on each executor by the join key. 
  3. **Merge:** Iterate through both sorted datasets and join matching rows.
* **Broadcast Hash Join (BHJ):** An optimized join strategy used when one table is very small. The Driver broadcasts a full copy of the small table to every Executor's RAM. The executors then perform a Hash lookup (no sorting required) as they read the large table. **It avoids a network shuffle entirely.**
* **Join Hints:** Instructions you pass to the Spark Catalyst Optimizer to force it to use a specific join strategy (e.g., forcing a Broadcast join).

### 2. Real-Life Scenario
**Scenario:** You are joining a 5 TB `web_traffic` fact table with a 50 MB `country_codes` dimension table.
* **The Problem with SMJ:** If Spark defaults to SMJ, it will shuffle the massive 5 TB table across the network, taking hours and consuming massive network I/O.
* **Spark's Solution (BHJ):** Spark sees the `country_codes` table is under its threshold (default 10MB, but configurable). It broadcasts the 50 MB to all executors. The 5 TB table stays exactly where it is. The join happens in-memory instantly, cutting a 3-hour job down to 10 minutes.

### 3. Interview Questions

* **Q: You are joining a 10 GB table and a 5 TB table. You decide to force a Broadcast Hash Join. What happens?**
  * *Companies:* Meta, Amazon.
  * *Answer:* The application will crash with an Out of Memory (OOM) error. The Driver has to pull the 10 GB table into its own memory before broadcasting it, which will likely crash the Driver. Even if the Driver survives, sending 10 GB to the RAM of every single Executor will crash the Executors.
* **Q: Why does Sort Merge Join sort the data before merging?**
  * *Companies:* Databricks, Snowflake.
  * *Answer:* Once data is sorted, merging is an $O(N)$ operation. The executor only needs to scan through the data once, moving pointers down the lists. If it wasn't sorted, it would require a nested loop ($O(N^2)$), which is impossibly slow for big data.
* **Q: How can you eliminate Shuffles in PySpark?**
  * *Companies:* Netflix, Apple.
  * *Answer:* By using Broadcast Hash Joins for dimension tables, or by ensuring both DataFrames are already bucketed/partitioned by the exact same join key before the join (co-located data).

---

## Module 5: Performance Tuning (Caching & Skew)

### 1. In-Depth Definitions
* **Caching (`.cache()` / `.persist()`):** Forcing Spark to store the intermediate results of a DataFrame in memory (or disk) so that subsequent Actions don't trigger recomputation of the entire DAG from the source.
* **Data Skew:** Occurs when data is unevenly distributed across partitions. This results in some Executors finishing their tasks in seconds, while one or two Executors get bogged down processing massive amounts of data (often crashing with OOM).
* **Salting:** A technique to fix data skew. You append a random integer (e.g., 1 to 10) to the skewed key. This forces Spark to split the massive skewed group into 10 smaller, evenly distributed partitions, allowing multiple Executors to process them in parallel.

### 2. Real-Life Scenario
**Scenario:** You are processing a 1 TB table of `user_events`. 40% of the events are generated by internal system bots, which all have `user_id = 'SYSTEM'`.
* **The Problem:** When you run `df.groupBy("user_id").count()`, 199 tasks finish instantly, but the 1 task assigned to the 'SYSTEM' key takes hours because it has to process 400 GB of data alone on a single CPU core.
* **Spark's Solution (Salting):** You create a new column `salted_user_id`. For normal users, it stays the same. For the 'SYSTEM' user, you randomly append a number from 1 to 50 (e.g., `SYSTEM_12`, `SYSTEM_45`). You `groupBy("salted_user_id")` first, which distributes the 400 GB across 50 different executors. Then you sum up those 50 results in a second, incredibly fast grouping.

### 3. Interview Questions

* **Q: You have a PySpark application where 199 tasks finish in 10 seconds, but 1 task takes 45 minutes. What is the problem and how do you fix it?**
  * *Companies:* Amazon, Google, Meta.
  * *Answer:* This is a classic symptom of Data Skew. One partition has significantly more data than the others. I would fix it using the "Salting" technique: appending a random number to the skewed join/group key to force the data to distribute across more partitions, and then performing a two-stage aggregation.
* **Q: What is the difference between `.cache()` and `.persist()`?**
  * *Companies:* Microsoft, Snowflake.
  * *Answer:* `.cache()` is just a shortcut for `.persist(StorageLevel.MEMORY_AND_DISK)`. `.persist()` allows you to define exactly where you want to store the data (e.g., purely in Memory, purely on Disk, or serialized formats).
* **Q: When should you NOT use `.cache()`?**
  * *Companies:* Databricks, Capital One.
  * *Answer:* You should not cache if you only trigger ONE action on the DataFrame. Caching takes up valuable RAM and has an overhead cost. It is only useful if you are calling multiple actions on the exact same intermediate DataFrame.
