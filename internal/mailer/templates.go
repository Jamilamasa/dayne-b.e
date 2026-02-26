package mailer

import "fmt"

func BuildSimpleEmail(title, body, ctaText, ctaURL string) string {
	ctaHTML := ""
	if ctaText != "" && ctaURL != "" {
		ctaHTML = fmt.Sprintf(`
			<p style="margin:24px 0;">
				<a href="%s" style="background:#0b5d6f;color:#ffffff;padding:12px 18px;border-radius:8px;text-decoration:none;font-weight:600;display:inline-block;">
					%s
				</a>
			</p>
		`, ctaURL, ctaText)
	}

	return fmt.Sprintf(`<!doctype html>
<html>
  <body style="margin:0;background:#f4f6f8;font-family:Arial,sans-serif;color:#1b1f23;">
    <div style="max-width:640px;margin:30px auto;background:#ffffff;border:1px solid #d5dbe0;border-radius:12px;overflow:hidden;">
      <div style="padding:20px 24px;background:#0b5d6f;color:#ffffff;">
        <h1 style="margin:0;font-size:20px;">%s</h1>
      </div>
      <div style="padding:24px;line-height:1.6;font-size:15px;">
        <p style="margin-top:0;">%s</p>
        %s
        <p style="margin-bottom:0;color:#6b7785;font-size:13px;">Sent from Dayne Debt Tracker</p>
      </div>
    </div>
  </body>
</html>`, title, body, ctaHTML)
}
