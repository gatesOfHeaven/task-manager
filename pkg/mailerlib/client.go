package mailerlib

import (
	"task-manager/pkg/envlib"

	gomail "gopkg.in/gomail.v2"
)

var dialer *gomail.Dialer

func Init() {
	cfg := envlib.SMTPConfig
	dialer = gomail.NewDialer(cfg.GetHost(), cfg.GetPort(), cfg.GetUsername(), cfg.GetPassword())
}

func SendVerificationEmail(to, name, verifyURL string) error {
	cfg := envlib.SMTPConfig

	m := gomail.NewMessage()
	m.SetAddressHeader("From", cfg.GetFromEmail(), cfg.GetFromName())
	m.SetAddressHeader("To", to, name)
	m.SetHeader("Subject", "Verify your email address")
	m.SetBody("text/plain", "Please verify your email by visiting: "+verifyURL)
	m.AddAlternative("text/html", buildVerificationHTML(name, verifyURL))

	return dialer.DialAndSend(m)
}

func SendInviteEmail(to, name, orgName, inviteURL string) error {
	cfg := envlib.SMTPConfig

	m := gomail.NewMessage()
	m.SetAddressHeader("From", cfg.GetFromEmail(), cfg.GetFromName())
	m.SetAddressHeader("To", to, name)
	m.SetHeader("Subject", "You've been invited to join "+orgName)
	m.SetBody("text/plain", "You've been invited to join "+orgName+". Accept your invitation: "+inviteURL)
	m.AddAlternative("text/html", buildInviteHTML(name, orgName, inviteURL))

	return dialer.DialAndSend(m)
}

func buildInviteHTML(name, orgName, inviteURL string) string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>You've been invited</title>
</head>
<body style="margin:0;padding:0;background-color:#f4f4f5;font-family:Arial,sans-serif;">
  <table width="100%" cellpadding="0" cellspacing="0" style="padding:40px 0;">
    <tr>
      <td align="center">
        <table width="560" cellpadding="0" cellspacing="0" style="background:#ffffff;border-radius:8px;overflow:hidden;box-shadow:0 2px 8px rgba(0,0,0,0.08);">
          <tr>
            <td style="background:#18181b;padding:32px 40px;">
              <p style="margin:0;color:#ffffff;font-size:20px;font-weight:700;letter-spacing:-0.3px;">Task Manager</p>
            </td>
          </tr>
          <tr>
            <td style="padding:40px;">
              <h1 style="margin:0 0 12px;font-size:24px;color:#18181b;font-weight:700;">You've been invited</h1>
              <p style="margin:0 0 8px;font-size:15px;color:#52525b;line-height:1.6;">Hi ` + name + `,</p>
              <p style="margin:0 0 32px;font-size:15px;color:#52525b;line-height:1.6;">
                You've been invited to join <strong>` + orgName + `</strong> on Task Manager. Click the button below to accept your invitation.
              </p>
              <table cellpadding="0" cellspacing="0">
                <tr>
                  <td style="border-radius:6px;background:#18181b;">
                    <a href="` + inviteURL + `"
                       style="display:inline-block;padding:14px 28px;color:#ffffff;font-size:15px;font-weight:600;text-decoration:none;border-radius:6px;">
                      Accept invitation
                    </a>
                  </td>
                </tr>
              </table>
              <p style="margin:32px 0 0;font-size:13px;color:#a1a1aa;line-height:1.6;">
                This invitation expires in 3 days. If you weren't expecting this, you can safely ignore this email.
              </p>
              <p style="margin:16px 0 0;font-size:12px;color:#d4d4d8;">
                If the button above doesn't work, copy and paste this URL into your browser:<br/>
                <a href="` + inviteURL + `" style="color:#71717a;word-break:break-all;">` + inviteURL + `</a>
              </p>
            </td>
          </tr>
          <tr>
            <td style="background:#f4f4f5;padding:24px 40px;border-top:1px solid #e4e4e7;">
              <p style="margin:0;font-size:12px;color:#a1a1aa;text-align:center;">
                &copy; 2026 Task Manager. All rights reserved.
              </p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`
}

func buildVerificationHTML(name, verifyURL string) string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Verify your email</title>
</head>
<body style="margin:0;padding:0;background-color:#f4f4f5;font-family:Arial,sans-serif;">
  <table width="100%" cellpadding="0" cellspacing="0" style="padding:40px 0;">
    <tr>
      <td align="center">
        <table width="560" cellpadding="0" cellspacing="0" style="background:#ffffff;border-radius:8px;overflow:hidden;box-shadow:0 2px 8px rgba(0,0,0,0.08);">
          <tr>
            <td style="background:#18181b;padding:32px 40px;">
              <p style="margin:0;color:#ffffff;font-size:20px;font-weight:700;letter-spacing:-0.3px;">Task Manager</p>
            </td>
          </tr>
          <tr>
            <td style="padding:40px;">
              <h1 style="margin:0 0 12px;font-size:24px;color:#18181b;font-weight:700;">Verify your email</h1>
              <p style="margin:0 0 8px;font-size:15px;color:#52525b;line-height:1.6;">Hi ` + name + `,</p>
              <p style="margin:0 0 32px;font-size:15px;color:#52525b;line-height:1.6;">
                Thanks for signing up. Click the button below to verify your email address and activate your account.
              </p>
              <table cellpadding="0" cellspacing="0">
                <tr>
                  <td style="border-radius:6px;background:#18181b;">
                    <a href="` + verifyURL + `"
                       style="display:inline-block;padding:14px 28px;color:#ffffff;font-size:15px;font-weight:600;text-decoration:none;border-radius:6px;">
                      Verify email address
                    </a>
                  </td>
                </tr>
              </table>
              <p style="margin:32px 0 0;font-size:13px;color:#a1a1aa;line-height:1.6;">
                This link expires in 24 hours. If you didn't create an account, you can safely ignore this email.
              </p>
              <p style="margin:16px 0 0;font-size:12px;color:#d4d4d8;">
                If the button above doesn't work, copy and paste this URL into your browser:<br/>
                <a href="` + verifyURL + `" style="color:#71717a;word-break:break-all;">` + verifyURL + `</a>
              </p>
            </td>
          </tr>
          <tr>
            <td style="background:#f4f4f5;padding:24px 40px;border-top:1px solid #e4e4e7;">
              <p style="margin:0;font-size:12px;color:#a1a1aa;text-align:center;">
                &copy; 2026 Task Manager. All rights reserved.
              </p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`
}
