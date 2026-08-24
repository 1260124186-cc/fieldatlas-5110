# Bug reproduction

1. Start the FieldAtlas HTTP service.
2. Create and submit one observation, then reject it with both a reviewer and a rejection note.
3. Create and submit a different observation.
4. Send a rejection review for the second observation without a rejection note, or send a review without a reviewer.
5. Inspect the HTTP result, the second observation status, and its event history.

**Actual result:** a later incomplete review can be accepted using values associated with an earlier review. The second observation changes state and receives a `reviewed` event.

**Expected result:** every review is validated only from the fields supplied for that request. An incomplete review is rejected and must not change the observation or append a review event.
