# Spark Execution Visualized

Use the carousel below to understand the difference between Narrow and Wide transformations, and how they define Tasks and Stages.

````carousel
## 1. Narrow Transformations (No Shuffle)
Imagine a teacher has 100 exam papers to grade. They hire 4 assistants (Executors).
The papers are split into 4 stacks of 25 papers (**4 Partitions**).

Each assistant gets 1 stack. Their instruction is:
1. Add 5 bonus marks to every paper (`.withColumn()`)
2. Throw away any paper that scored below 50 (`.filter()`)

**Notice:** Assistant #1 does NOT need to talk to Assistant #2. They can work completely independently on their own stack. This is a **Narrow Transformation**.

```mermaid
flowchart TD
    subgraph Stage 1: Narrow Transformations
        direction TB
        P1[Partition 1<br/>Assistant 1] --> Task1[Task 1:<br/>Add 5 marks<br/>Filter < 50]
        P2[Partition 2<br/>Assistant 2] --> Task2[Task 2:<br/>Add 5 marks<br/>Filter < 50]
        P3[Partition 3<br/>Assistant 3] --> Task3[Task 3:<br/>Add 5 marks<br/>Filter < 50]
        P4[Partition 4<br/>Assistant 4] --> Task4[Task 4:<br/>Add 5 marks<br/>Filter < 50]
    end
```

<!-- slide -->
## 2. Wide Transformations (The Shuffle)
Now, the teacher says: *"Group the papers by Department (Math, Science, History) and count them."* (`.groupBy("department").count()`)

Assistant #1 has some Math, some Science. Assistant #2 also has some Math, some Science.
To count all Math papers, they MUST group all Math papers together on one desk.

They have to physically throw papers across the room to each other based on the department.
*   All Math papers go to Assistant 1.
*   All Science papers go to Assistant 2.
*   All History papers go to Assistant 3.

This physical movement of data across the room (network) is a **Shuffle**. This is a **Wide Transformation**.

```mermaid
flowchart TD
    subgraph Stage 1: Reading & Filtering
        Task1[Assistant 1]
        Task2[Assistant 2]
        Task3[Assistant 3]
        Task4[Assistant 4]
    end

    Shuffle((SHUFFLE / NETWORK TRANSFER))
    
    Task1 --> Shuffle
    Task2 --> Shuffle
    Task3 --> Shuffle
    Task4 --> Shuffle

    subgraph Stage 2: Grouping & Counting
        Math[Assistant 1:<br/>Receives ALL Math]
        Sci[Assistant 2:<br/>Receives ALL Science]
        Hist[Assistant 3:<br/>Receives ALL History]
    end
    
    Shuffle --> Math
    Shuffle --> Sci
    Shuffle --> Hist
```

<!-- slide -->
## 3. What is a Stage?
A Stage is NOT a place where data is held (like Git staging). A Stage is a **Phase of Execution**.

Because a **Shuffle** requires everyone to stop, throw data across the room, and wait until all data has landed before they can continue, Spark has to draw a hard line in the execution plan.

*   **Stage 1:** Everything that can be done *before* the shuffle (Narrow).
*   *-- SHUFFLE HAPPENS HERE --*
*   **Stage 2:** Everything that happens *after* the data is reorganized (Wide).

A Wide Transformation is the wall that ends one Stage and begins the next.

<!-- slide -->
## 4. The Final Hierarchy Map
Let's put it all together using the code from the check-in question.

```python
# CODE
df1 = spark.read.csv("data.csv")           # 50 Partitions
df2 = df1.filter(col("age") > 18)          # Narrow
df3 = df2.select("name", "department")     # Narrow
df4 = df3.groupBy("department").count()    # WIDE! (Shuffle)
df4.write.parquet("output/")               # Action
```

```mermaid
flowchart TD
    subgraph Job 1 [Job 1: Triggered by df4.write()]
        direction TB
        subgraph Stage 1 [Stage 1: The Pre-Shuffle Phase]
            direction LR
            T1[Task 1<br/>Partition 1] --> F1[Filter & Select]
            T2[Task 2<br/>Partition 2] --> F2[Filter & Select]
            TN[... Tasks 3 to 50 ...]
        end
        
        Shuffle((SHUFFLE ACROSS NETWORK))
        
        subgraph Stage 2 [Stage 2: The Post-Shuffle Phase]
            direction LR
            G1[Task 1<br/>Count Dept A]
            G2[Task 2<br/>Count Dept B]
            GN[... Task N ...]
        end
        
        Stage 1 --> Shuffle
        Shuffle --> Stage 2
    end
```
````
