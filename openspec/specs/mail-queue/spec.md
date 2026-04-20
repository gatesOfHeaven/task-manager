## ADDED Requirements

### Requirement: Worker processes jobs from Redis queue
The system SHALL run a single background worker goroutine that continuously BRPOPs jobs from the `mail_queue` Redis list and dispatches them by job type.

#### Scenario: Worker dispatches a valid job
- **WHEN** a job is present in `mail_queue`
- **THEN** the worker pops it, parses the JSON payload, and invokes the appropriate handler

### Requirement: Failed send retried with exponential backoff
If a mail send fails, the worker SHALL wait and re-enqueue the job with `attempt` incremented. Backoff: attempt 1 → 30s, attempt 2 → 2 minutes.

#### Scenario: First failure triggers 30-second retry
- **WHEN** a send job with `attempt: 0` fails
- **THEN** the worker waits 30 seconds and re-queues the job with `attempt: 1`

#### Scenario: Second failure triggers 2-minute retry
- **WHEN** a send job with `attempt: 1` fails
- **THEN** the worker waits 2 minutes and re-queues the job with `attempt: 2`

### Requirement: Job dead-lettered after max attempts
If a job fails on attempt 3, the worker SHALL push it to `mail_queue_dead` and log an error. The job SHALL NOT be re-queued.

#### Scenario: Job moved to dead-letter queue
- **WHEN** a send job with `attempt: 2` fails
- **THEN** the job is pushed to `mail_queue_dead`
- **AND** an error is logged
- **AND** the job is not pushed back to `mail_queue`

### Requirement: Verification email sent via MailerSend
The `send_verification_email` job handler SHALL call the MailerSend API to send an HTML email containing a verification link of the form `{APP_URL}/verify-email?token={token}`.

#### Scenario: Successful email delivery
- **WHEN** the worker processes a `send_verification_email` job
- **THEN** MailerSend API is called with the recipient email, name, and HTML body containing the verification URL

### Requirement: Invite email sent via MailerSend
The `send_invite_email` job handler SHALL call the MailerSend API to send an HTML email to the invited user containing a link of the form `{APP_URL}/invite/accept?token={token}` and the organization name.

#### Scenario: Successful invite email delivery
- **WHEN** the worker processes a `send_invite_email` job
- **THEN** MailerSend API is called with the recipient email and HTML body containing the invite URL and org name
