# Understanding the Dutch National Flag Algorithm

Stop memorizing the code. Instead, memorize the **Four Zones**.

At any point during the algorithm, the array is divided into exactly four zones by your three pointers (`l`, `m`, `h`):

```text
[ 0, 0, 0, | 1, 1, 1, | ?, ?, ?, ?, ?, | 2, 2 ]
           ^          ^                ^
           l          m                h
```

1.  **The Zero Zone `[0 to l-1]`:** Everything here is strictly `0`.
2.  **The One Zone `[l to m-1]`:** Everything here is strictly `1`.
3.  **The Unknown Zone `[m to h]`:** The unexplored territory.
4.  **The Two Zone `[h+1 to end]`:** Everything here is strictly `2`.

The entire goal of the algorithm is for `m` to march forward and shrink the **Unknown Zone** to zero. The loop ends when `m > h` because there is no more unknown territory!

### The "Why" behind the Swaps

When `m` is looking at a new number in the Unknown Zone, there are 3 cases:

````carousel
### Case 1: We found a 1 (`nums[m] == 1`)

```text
[ 0, 0, | 1, 1, | 1, ?, ?, | 2 ]
        ^       ^          ^
        l       m          h
```
**What happens:** 
The `1` is already exactly where it belongs—attached to the right side of the One Zone! 
**Action:** 
We simply expand the One Zone by moving `m` forward. 
`m++`

<!-- slide -->
### Case 2: We found a 2 (`nums[m] == 2`)

```text
[ 0, 0, | 1, 1, | 2, ?, 0, | 2 ]
        ^       ^          ^
        l       m          h
```
**What happens:** 
This `2` belongs at the end. We swap it with `h`.
**The Trap:** 
After swapping, `m` just received a `0` from the end. Because `h` was pointing at the *Unknown Zone*, the thing we swapped back to `m` is **UNKNOWN**. 
**Action:** 
We expand the Two Zone (`h--`), but `m` **MUST STAY PUT** to evaluate the new unknown number on the next loop!

<!-- slide -->
### Case 3: We found a 0 (`nums[m] == 0`)

```text
[ 0, 0, | 1, 1, | 0, ?, ?, | 2 ]
        ^       ^          ^
        l       m          h
```
**What happens:** 
This `0` belongs at the front. We swap it with `l`. 
**The Magic Trick:** 
What did `m` get back? There are only two possibilities for where `m` and `l` are:
1. **`l` and `m` are at the exact same index:** We just swapped the `0` with itself. Obviously, we can safely move both forward.
2. **`m` is ahead of `l`:** How did `m` get ahead of `l`? Look at the code! The *only* time `m` moves forward without `l` moving is when we find a `1`. Therefore, if `m` is ahead of `l`, the entire gap between them is filled 100% with `1`s. So, `l` is definitely pointing at a `1`!
Since `m` either swapped with itself or received a guaranteed `1`, we don't need to evaluate it again. 
**Action:** 
We safely expand the Zero Zone (`l++`) AND the One Zone (`m++`)!
````
