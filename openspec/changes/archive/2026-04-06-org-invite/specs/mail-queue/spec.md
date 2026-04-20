## ADDED Requirements

### Requirement: Invite email sent via MailerSend
The `send_invite_email` job handler SHALL call the MailerSend API to send an HTML email to the invited user containing a link of the form `{APP_URL}/invite/accept?token={token}` and the organization name.

#### Scenario: Successful invite email delivery
- **WHEN** the worker processes a `send_invite_email` job
- **THEN** MailerSend API is called with the recipient email and HTML body containing the invite URL and org name
