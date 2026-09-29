# Topic 10: Absolute Imports and Memory Management

## 1. Go Imports (No Relative Paths!)
In Node.js or Python, you can import files using relative paths like `require('../../myFolder/myFile')`.
**Go strictly forbids relative imports.**

To import a package in Go, you MUST use the **Absolute Module Path**.
The formula is: `"Module_Name/Folder_Name"`

*   **Step 1:** Look at your `go.mod` file. What is the module name? (e.g., `module company_cache`).
*   **Step 2:** Look at the folder you want to import. (e.g., the folder `cache`).
*   **Step 3:** The import statement is: `import "company_cache/cache"`.

## 2. Lazy Evaluation vs Garbage Collection
When building systems like Rate Limiters or Caches, we deal with time-based expirations. There are two mechanisms that work together:

### Lazy Evaluation (For Logic & Speed)
Instead of running a background loop to constantly check if items have expired, we do it **lazily** during the `Get` request.
*   When a user asks for a key, we check if `time.Now() > expiresAt`. 
*   If it is expired, we simply return `false` (pretending it doesn't exist).
*   **Why?** It is blazing fast and requires zero background CPU usage.

### Background Sweeper / Garbage Collector (For Memory)
Lazy evaluation handles the *logic*, but it does not delete the data from RAM. 
Because we use a Read Lock (`RLock`) during a `Get` request, we are NOT allowed to delete the key from the map (deleting is a write operation, which would cause a crash).
*   If we never delete the keys, the server will eventually crash from Out-Of-Memory (OOM).
*   **The Solution:** We create a background Goroutine (a "Garbage Collector"). Its *only* job is to wake up every few minutes, grab a full Write Lock (`Lock`), loop through the map, and physically `delete()` the expired keys to free up RAM.
