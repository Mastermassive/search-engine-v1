## Phase 1: Multi-Word Search

### Issue
-The `Intersect` function could read past the end of a postings list when comparing arrays of different lengths.

#### Root Cause
- After incrementing index the function continued to execute the other if statement while index was out of bounds.

#### Fix
- Continue the loop after each index advancement.