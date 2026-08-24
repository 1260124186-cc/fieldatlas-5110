# Bug reproduction

1. Start the FieldAtlas HTTP service.
2. Send a request to create an observation, then cancel the client request before the server finishes handling it (for example, cancel a request with a short client-side timeout or an explicit cancellation).
3. Inspect the response and the stored observations/events.

**Actual result:** a cancelled request can still receive a successful creation result, and the cancelled submission can remain stored with a related event.

**Expected result:** once the client cancels the request, the server must not treat it as a successful creation and must not leave an observation or event from that cancelled submission.
