package mail_worker

const (
	JobTypeSendVerificationEmail = "send_verification_email"
	JobTypeSendInviteEmail       = "send_invite_email"

	MailQueueKey      = "mail_queue"
	MailDeadLetterKey = "mail_queue_dead"
)

type Job struct {
	Type    string `json:"type"`
	UserID  string `json:"user_id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Token   string `json:"token"`
	OrgName string `json:"org_name"`
	Attempt int    `json:"attempt"`
}
