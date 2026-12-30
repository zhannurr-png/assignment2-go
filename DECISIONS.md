### 1. Race experiment: your table and what you saw. Did the count ever come out right while -race still reported a race? Why is that possible?
-  final code: all 1001 requests were counted correctly. The /stats endpoint reported 1001 requests, and -race did not report any data races.
- using a counter without protection: the counter sometimes showed a smaller number: 997, 995 or 999 instead of 1001. In two runs, it showed the correct number, but -race still reported a data race. This happens because several goroutines can update the counter at the same time and some updates can be lost.
- using a store without protection: the server crashed in 4 out of 5 runs because multiple goroutines tried to write to the map at the same time. Go reported fatal error: concurrent map writes.
### 2. Where do you use RLock and where Lock? What could go wrong if Snapshot returned the internal map instead of a copy?
- I use RLock in Get, Snapshot and Len because these methods only read data. Also use Lock in Set and Delete because they change the map. Snapshot returns a copy of the map, not the original one. This prevents other requests from changing the map while the server prepares a JSON response.

### 3. How does your worker learn that it must stop, and how does main know that it has stopped? What happens if main does not wait?
- I use signal.NotifyContext in main.go to detect Ctrl+C. When the context is canceled, the worker receives the signal through ctx.Done() and stops. The worker stops the ticker and closes the done channel. The main function waits for this channel before exiting, so the worker can finish correctly.

### 4. Change request (describe, do not implement): /stats must also show how many requests ended with a 4xx status. Where do you count them, and what protects the new counter?
- I would add this feature to the countRequests middleware because every request passes through it and create a statusWriter to save the response status code. Then the middleware could check if the status is between 400 and 499. I would also add an atomic.Int64 counter for client errors and include it in the /stats response.

### 5. Checkpoint: 
- I complete the checkpoint by myself, but I don't change the complete code. Because all four official checks passed: 405 and 404, 400 and 404 counted in /stats, the load generator with 1001 sent and 1001 reported, and Ctrl+C under load.

## Checkpoint – week 4 practice, 31.12.2026

Zhannur, SE-2524. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 5, ~ 1, ✗ 0), in writing.
- Bug forecast (on my own): 0 of 1 symptoms forecast right.
- Warm-up from memory: 6 of 9 right from memory.
- Checker: 9 of 9 requirements passed; 1138 parallel requests sent, 1138 counted.
- Recall: 6 of 6 answers about my code exactly right.

### Official check (A2 handout)

| #   | Check                       | Result | Note                                                                                                            |
| --- | --------------------------- | ------ | --------------------------------------------------------------------------------------------------------------- |
| 1   | starts with -race, 405, 404 | Passed | go run -race . and two curl commands. PUT /data gave 405 "method not allowed", /nope gave 404 "path not found". |
| 2   | 400 and 404, both counted   | Passed | Got 400 and 404. Requests went from 1 to 4.                                                                     |
| 3   | load generator, no race     | Passed | Ran the load generator: 1001 sent, 1001 reported. No data race in the server's terminal.                        |
| 4   | Ctrl+C under load           | Passed | Pressed Ctrl+C during the load. Saw "worker stopped" and "server stopped", no exit status.                      |

- The place, or “none found”: none found
- Why it is too long – or why every line there needs the lock: In Snapshot the lock covers only creating the new map and copying s.data into it. The copy needs the lock because another request could call Set or Delete at the same time, which is a data race.

#### Requirements sweep

| ID  | Requirement                                                                  | Result | Note |
| --- | ---------------------------------------------------------------------------- | ------ | ---- |
| H1  | POST /data stores the pair: 201; bad JSON, missing or empty field: 400       | OK     | –    |
| H2  | GET /data returns all pairs as one JSON object                               | OK     | –    |
| H3  | GET /data/{key}: 200 or 404                                                  | OK     | –    |
| H4  | DELETE /data/{key}: 200 or 404                                               | OK     | –    |
| H5  | GET /stats: requests, keys, uptime_seconds                                   | OK     | –    |
| H6  | Method patterns on ServeMux: wrong method 405, unknown path 404              | OK     | –    |
| C1  | The store is protected by a mutex                                            | OK     | –    |
| C2  | The request counter is protected                                             | OK     | –    |
| C3  | Every request is counted, also 400, 404 and 405                              | OK     | –    |
| C4  | go run -race . reports nothing under load; the README says how it was tested | OK     | –    |
| W1  | Prints requests and keys every 5 seconds with a time.Ticker                  | OK     | –    |
| W2  | Stops on a signal, the loop uses select                                      | OK     | –    |
| W3  | Stops the ticker and reports; main waits for it                              | OK     | –    |
| D1  | main catches SIGINT and SIGTERM                                              | OK     | –    |
| D2  | Shutdown with a timeout; running requests finish                             | OK     | –    |
| D3  | http.ErrServerClosed is not an error; final message, exit code 0             | OK     | –    |
| G1  | Store[K comparable, V any] with Set, Get, Delete, Snapshot (a copy)          | OK     | –    |
| G2  | The server uses Store[string, string]                                        | OK     | –    |

### Checker (check.go)

| ID  | Requirement                                                            | Result | Note |
| --- | ---------------------------------------------------------------------- | ------ | ---- |
| H1  | POST /data stores the pair: 201; bad JSON, missing or empty field: 400 | Passed | –    |
| H2  | GET /data returns all pairs as one JSON object                         | Passed | –    |
| H3  | GET /data/{key}: 200 or 404                                            | Passed | –    |
| H4  | DELETE /data/{key}: 200 or 404                                         | Passed | –    |
| H5  | GET /stats: requests, keys, uptime_seconds                             | Passed | –    |
| H6  | Method patterns on ServeMux: wrong method 405, unknown path 404        | Passed | –    |
| C1  | The store is protected by a mutex                                      | Passed | –    |
| C2  | The request counter is protected                                       | Passed | –    |
| C3  | Every request is counted, also 400, 404 and 405                        | Passed | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                     | Req. | Topic                        | Result | My prediction or written answer                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Did what A2 asks |
| ------------------------ | ---- | ---------------------------- | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| Why a copy?              | G1   | Mutex, atomic, races         | ✓      | Snapshot in store.go takes the read lock, copies every key and value into a new map, and returns that copy. If it returned s.data itself, the caller would get a reference to the same map, and the lock would already be released when Snapshot returns. Then listPairs in server.go would read the map without the lock while it encodes it to JSON, and at the same moment another request could write to it in Set. That is a data race, and Go can stop the whole server with fatal error: concurrent map iteration and map write. | yes              |
| Same key twice           | H1   | HTTP: routes, statuses, JSON | ~      | 201 and 201. GET gives {"key":"k1","value":"v2"}. keys grows by 1.                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | –                |
| Two readers, two seconds | C1   | Mutex, atomic, races         | ✓      | About 2 seconds, not 4: Get uses RLock, so both readers hold the lock at the same time.                                                                                                                                                                                                                                                                                                                                                                                                                                                 | –                |
| Forget one return        | H3   | HTTP: routes, statuses, JSON | ✓      | status 404. Body has two JSON lines: {"error":"key none not found"} and {"key":"none","value":""}. Srver log: superfluous response.WriteHeader call.                                                                                                                                                                                                                                                                                                                                                                                    | –                |
| A slice as a key         | G2   | Generics                     | ✓      | []string doesn't satisfy comparable. K must be comparable because map keys are compared with ==, and slices can't be. V is only stored, so any is enough.                                                                                                                                                                                                                                                                                                                                                                               | –                |
| Follow the stop signal   | W2   | Channels, select, context    | ✓      | Ctrl+C cancels ctx from signal.NotifyContext in main.go. In worker.go, case <-ctx.Done() stops the worker and closes done. main waits for it with <-workerDone.                                                                                                                                                                                                                                                                                                                                                                         | –                |

### Bug forecast – on my own

| Bug           | My forecast                                                                              | What I saw                                                                                          | Result |
| ------------- | ---------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- | ------ |
| Five of what? | The code will still compile, but the timeout becomes 5 nanoseconds instead of 5 seconds. | check.go: FAIL D2, the connection was cut. Server log: "shutdown error: context deadline exceeded". | ~      |

### Recall – my code from memory

| Question                                                                         | My answer                                     | Result |
| -------------------------------------------------------------------------------- | --------------------------------------------- | ------ |
| The exact name and type of your request counter, and the line that increases it. | requests atomic.Int64, s.requests.Add(1)      | ✓      |
| Which of your store methods use RLock, which use Lock?                           | RLock: Get, Snapshot, Len. Lock: Set, Delete. | ✓      |
| Write the case that stops your worker, word for word.                            | case <-ctx.Done():                            | ✓      |
| The line in main that waits for the worker.                                      | <-workerDone                                  | ✓      |
| The timeout of your Shutdown, and the context it is made from.                   | 5*time.Second, from context.Background()      | ✓      |
| The full signature of your Get method, with the receiver.                        | func (s *Store[K, V]) Get(k K) (V, bool)      | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint
I didn't change the code because all checks passed.