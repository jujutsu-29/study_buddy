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
* [Databricks: Spark SQL and Catalyst Optimizer](https://databricks.com/blog/2015/04/13/deep-dive-into-spark-sqls-catalyst-optimizer.html)
* [Spark Internals: Wide vs Narrow Dependencies](https://medium.com/@goyalsaurabh66/spark-basics-rdds-stages-tasks-and-dag-e00f50bb6a85)
