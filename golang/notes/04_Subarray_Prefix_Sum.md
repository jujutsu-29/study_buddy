# Mind Map: The Contiguous Subarray Survival Guide

When an interview question asks for a **Contiguous Subarray** (a continuous block of array elements), you must immediately look at the constraints. The numbers in the array dictate your entire strategy.

## 🚦 Phase 1: Choosing the Weapon
**Question:** Does the array contain Negative Numbers?

### ❌ NO (Positive Numbers Only) ➡️ SLIDING WINDOW
*   **Why:** If you add a positive number, the sum goes UP. If you remove a number, the sum goes DOWN. Because the math is predictable, you can safely "slide" a window (Two Pointers) across the array like a caterpillar.
*   **Examples:** *Minimum Size Subarray Sum*, *Longest Substring Without Repeating Characters*.

### ✅ YES (Contains Negatives) ➡️ PREFIX SUM + HASH MAP
*   **Why:** If you add a `-5`, your sum just went DOWN. The caterpillar logic breaks completely because expanding the window doesn't guarantee a larger sum. We must use mathematical history (Prefix Sums) instead of pointers.

---

## 🧠 Phase 2: Prefix Sum + Hash Map (The Intuition)

Stop thinking about arrays. Think about a **Highway with Mile Markers**.

### The Setup
*   You are driving down a highway starting at Mile `0`.
*   You want to find a stretch of road that is exactly `K = 3` miles long.
*   The array `[1, -1, 1, 1, 1]` is just the distance between mile markers. 
*   **Running Sum** = The current Mile Marker you are parked at.

### The Logic (The "Aha!" Moment)
You are currently parked at **Mile Marker 10** (`runningSum = 10`).
You want a segment of road ending right at your car that is exactly **3 miles long** (`K = 3`).

*Where must that segment have started?*
It **must** have started at `10 - 3 = 7`. (Mile Marker 7).

So, you don't need to look backwards at the road. You just look at your notebook (The Hash Map) and ask:
**"Have I ever driven past Mile Marker 7?"**

1. If your notebook says "No", then a 3-mile stretch ending here is impossible.
2. If your notebook says "Yes, I passed Mile Marker 7 exactly two times earlier", that means there are exactly **2 different continuous stretches of road** that end at your car and are exactly 3 miles long!

### The Formula
`target_past_marker = runningSum - K`
`total_valid_subarrays += notebook[target_past_marker]`

### Why do we initialize `notebook[0] = 1`?
Before you start driving, you are parked at Mile `0`. You have seen Mile `0` exactly one time. If `K=3` and you reach Mile `3`, you need to look for `3 - 3 = 0`. You need to know that Mile `0` existed!
