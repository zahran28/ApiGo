package mailer

import (
	"fmt"
	"zaza/internal/domain/entity"

	"github.com/resend/resend-go/v3"
	"zaza/internal/pkg/currency"
	"zaza/internal/pkg/resilience"
	"time"
	"context"
)

// EmailSender adalah interface yang digunakan oleh usecase untuk kirim email.
type EmailSender interface {
	SendPasswordReset(ctx context.Context, toEmail, resetLink string) error
	SendProductUpdate(ctx context.Context, toEmail, productName, updateDetails string) error
	SendPaymentSuccess(ctx context.Context, toEmail string, order *entity.Order, trackingURL string) error
	SendOrderConfirmation(ctx context.Context, toEmail string, order *entity.Order, trackingURL string, pdfBytes []byte) error
	SendOrderReceived(ctx context.Context, toEmail string, order *entity.Order, trackingURL string) error
	SendPromo(ctx context.Context, toEmail, promoName, promoCode string) error
	SendAccountDeactivated(ctx context.Context, toEmail, reason string) error
	SendAccountDeactivatedSelf(ctx context.Context, toEmail string) error
	SendAccountReactivated(ctx context.Context, toEmail string) error
	SendOTP(ctx context.Context, toEmail, otpCode string) error
	SendBroadcast(ctx context.Context, toEmail, title, content string) error
	SendRefundSuccessEmail(ctx context.Context, toEmail string, data RefundEmailData) error
	SendOrderUpdate(ctx context.Context, toEmail string, order *entity.Order, status, message string) error
	SendRaw(ctx context.Context, toEmail, subject, body string) error
}

type ResendMailer struct {
	client    *resend.Client
	fromEmail string
	cb        resilience.CircuitBreakerWrapper
}

func NewResendMailer(apiKey, fromEmail string) *ResendMailer {
	client := resend.NewClient(apiKey)
	return &ResendMailer{
		client:    client,
		fromEmail: fromEmail,
		cb:        resilience.NewCircuitBreaker("resend_api", 5, 30*time.Second),
	}
}

func (m *ResendMailer) sendEmailWithCB(ctx context.Context, params *resend.SendEmailRequest) (*resend.SendEmailResponse, error) {
	respAny, err := m.cb.Execute(func() (interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		resp, err := m.client.Emails.Send(params)
		if err != nil {
			// HIGH-18: Enhanced logging for infrastructure failures
			fmt.Printf("[MAILER ERROR] Failed to send email to %v. Error: %v\n", params.To, err)
			return nil, err
		}
		return resp, nil
	})
	if err != nil {
		return nil, err
	}
	return respAny.(*resend.SendEmailResponse), nil
}

// layoutTemplate provides a premium and consistent base HTML layout for all emails.
func layoutTemplate(headerTitle, content string) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<style>
  @import url('https://fonts.googleapis.com/css2?family=Outfit:wght@400;600;900&family=Inter:wght@400;700&display=swap');
  body { font-family: 'Inter', Helvetica, Arial, sans-serif; background-color: #ffffff; margin: 0; padding: 0; -webkit-font-smoothing: antialiased; }
  .wrapper { background-color: #f4f4f4; padding: 40px 10px; }
  .container { max-width: 600px; margin: 0 auto; background-color: #ffffff; border: 1px solid #e0e0e0; }
  .header { background-color: #000000; color: #ffffff; padding: 50px 40px; text-align: center; }
  .header h1 { margin: 0; font-family: 'Outfit', sans-serif; font-size: 32px; font-weight: 900; letter-spacing: 4px; text-transform: uppercase; }
  .accent-bar { height: 4px; background-color: #111; }
  .content { padding: 40px; color: #111111; }
  .content h2 { font-family: 'Outfit', sans-serif; font-size: 24px; font-weight: 900; text-transform: uppercase; margin-top: 0; margin-bottom: 20px; line-height: 1.2; }
  .content p { font-size: 15px; line-height: 1.7; color: #444444; margin-bottom: 20px; }
  
  .info-card { border: 1px solid #eeeeee; padding: 25px; background-color: #fafafa; margin-bottom: 30px; }
  .info-title { font-family: 'Outfit', sans-serif; font-size: 12px; font-weight: 900; color: #888; text-transform: uppercase; letter-spacing: 1px; margin-bottom: 15px; border-bottom: 1px solid #eee; padding-bottom: 8px; }
  .info-grid { display: block; margin-bottom: 20px; }
  .info-item { margin-bottom: 15px; }
  .info-label { font-size: 11px; font-weight: 700; color: #999; text-transform: uppercase; margin-bottom: 4px; }
  .info-value { font-size: 14px; font-weight: 700; color: #111; }

  .cart-table { width: 100%%; border-collapse: collapse; margin: 20px 0; }
  .cart-item-row td { padding: 15px 0; border-bottom: 1px solid #eeeeee; }
  .cart-item-name { font-weight: 700; font-size: 14px; color: #111; text-transform: uppercase; }
  .cart-item-meta { font-size: 12px; color: #666; margin-top: 4px; }
  .cart-item-price { font-weight: 900; text-align: right; color: #111; }

  .totals-row td { padding: 8px 0; font-size: 14px; color: #666; }
  .grand-total td { padding-top: 20px; font-size: 20px; font-weight: 900; color: #000; text-transform: uppercase; border-top: 2px solid #111; }

  .button-container { text-align: center; margin: 40px 0; }
  .button { display: inline-block; background-color: #000000; color: #ffffff !important; text-decoration: none; padding: 18px 40px; font-family: 'Outfit', sans-serif; font-weight: 900; font-size: 14px; text-transform: uppercase; letter-spacing: 1px; transition: 0.3s; }
  
  .footer { padding: 40px; text-align: center; font-size: 11px; color: #999999; letter-spacing: 1px; }
  .footer-links { margin-bottom: 20px; }
  .footer-links a { color: #111; text-decoration: none; font-weight: 700; margin: 0 10px; }
</style>
</head>
<body>
  <div class="wrapper">
    <div class="container">
      <div class="header">
        <h1>%s</h1>
      </div>
      <div class="accent-bar"></div>
      <div class="content">
        %s
      </div>
      <div class="footer">
        <div class="footer-links">
          <a href="#">STORE</a> | <a href="#">TRACKING</a> | <a href="#">TERMS</a>
        </div>
        &copy; 2026 ZAZA STUDIO. ALL RIGHTS RESERVED.<br>
        ELITE RETAIL MANIFEST SYSTEM V1.0
      </div>
    </div>
  </div>
</body>
</html>
`, headerTitle, content)
}

func (m *ResendMailer) SendPasswordReset(ctx context.Context, toEmail, resetLink string) error {
	content := fmt.Sprintf(`
		<h2>Credential Recovery</h2>
		<p>YOU ARE RECEIVING THIS DATA TRANSMISSION BECAUSE A REQUEST WAS INITIATED TO RESET THE SECURITY CREDENTIALS FOR THE ACCOUNT ASSOCIATED WITH <strong>%s</strong>.</p>
		<p>IF THIS ACTION WAS NOT AUTHORIZED BY YOU, PLEASE DISREGARD THIS CLEARANCE SIGNAL IMMEDIATELY.</p>
		<div class="button-container">
			<a href="%s" class="button">RESET CREDENTIALS</a>
		</div>
	`, toEmail, resetLink)

	htmlBody := layoutTemplate("ZAZA SECURITY", content)

	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("Zaza Security <%s>", m.fromEmail),
		To:      []string{toEmail},
		Subject: "ZAZA: Security Credential Recovery Request",
		Html:    htmlBody,
	}

	_, err := m.sendEmailWithCB(ctx, params)
	return err
}

func (m *ResendMailer) SendProductUpdate(ctx context.Context, toEmail, productName, updateDetails string) error {
	content := fmt.Sprintf(`
		<h2>Manifest Update</h2>
		<p>UPDATED SPECIFICATIONS FOR: <strong>%s</strong></p>
		<div class="info-card">
			<div class="info-title">DETAILS</div>
			<p style="margin: 0; color: #111; font-weight: 700; text-transform: uppercase;">%s</p>
		</div>
		<div class="button-container">
			<a href="#" class="button">VIEW PRODUCT</a>
		</div>
	`, productName, updateDetails)

	htmlBody := layoutTemplate("ZAZA STUDIO", content)

	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("Zaza Updates <%s>", m.fromEmail),
		To:      []string{toEmail},
		Subject: fmt.Sprintf("ZAZA MANIFEST: %s Updated", productName),
		Html:    htmlBody,
	}

	_, err := m.sendEmailWithCB(ctx, params)
	return err
}

func (m *ResendMailer) SendPaymentSuccess(ctx context.Context, toEmail string, order *entity.Order, trackingURL string) error {
	return m.renderOrderEmail(ctx, toEmail, order, trackingURL, nil, "SUCCESS")
}

func (m *ResendMailer) SendOrderConfirmation(ctx context.Context, toEmail string, order *entity.Order, trackingURL string, pdfBytes []byte) error {
	return m.renderOrderEmail(ctx, toEmail, order, trackingURL, pdfBytes, "CONFIRMATION")
}

func (m *ResendMailer) SendOrderReceived(ctx context.Context, toEmail string, order *entity.Order, trackingURL string) error {
	return m.renderOrderEmail(ctx, toEmail, order, trackingURL, nil, "RECEIVED")
}

func (m *ResendMailer) renderOrderEmail(ctx context.Context, toEmail string, order *entity.Order, trackingURL string, pdfBytes []byte, mode string) error {
	var itemsHTML string
	for _, item := range order.Items {
		meta := fmt.Sprintf("Qty: %d", item.Quantity)
		if item.Size != "" {
			meta += fmt.Sprintf(" | Size: %s", item.Size)
		}
		if item.TaxAmount > 0 {
			meta += fmt.Sprintf(" | Tax: %s", currency.FormatIDR(item.TaxAmount))
		}
		itemsHTML += fmt.Sprintf(`
			<tr class="cart-item-row">
				<td>
					<div class="cart-item-name">%s</div>
					<div class="cart-item-meta">%s</div>
				</td>
				<td class="cart-item-price">%s</td>
			</tr>
		`, item.ProductName, meta, currency.FormatIDR(item.Subtotal+item.TaxAmount))
	}

	addr := order.Address
	addressBlock := "ADDRESS NOT PROVIDED"
	recipientName := "GUEST CUSTOMER"
	contactInfo := "-"
	if addr != nil {
		recipientName = addr.Recipient
		contactInfo = fmt.Sprintf("%s / %s", addr.Email, addr.Phone)
		addressBlock = fmt.Sprintf("%s<br>%s, %s<br>%s %s<br>%s",
			addr.AddressLine1, addr.Subdistrict, addr.City, addr.Province, addr.PostalCode, addr.Country)
	}

	headerTitle := "ZAZA STUDIO"
	mainMessage := fmt.Sprintf("THANK YOU FOR YOUR PURCHASE. YOUR ORDER <strong>#%s</strong> HAS BEEN SECURED AND IS CURRENTLY EN ROUTE TO PACKAGING.", order.OrderNumber)
	subjectPrefix := "ZAZA CONFIRMATION"

	if mode == "RECEIVED" {
		headerTitle = "ORDER RECEIVED"
		mainMessage = fmt.Sprintf("WE HAVE RECEIVED YOUR ORDER <strong>#%s</strong>. PLEASE COMPLETE YOUR PAYMENT TO PROCEED WITH SHIPMENT.", order.OrderNumber)
		subjectPrefix = "ZAZA ORDER"
	}

	content := fmt.Sprintf(`
		<h2>Logistics %s</h2>
		<p>%s</p>
		
		<div class="info-card">
			<div class="info-title">SHIP TO</div>
			<div class="info-grid">
				<div class="info-item">
					<div class="info-label">RECIPIENT</div>
					<div class="info-value">%s</div>
				</div>
				<div class="info-item">
					<div class="info-label">CONTACT</div>
					<div class="info-value">%s</div>
				</div>
				<div class="info-item" style="margin-bottom: 0;">
					<div class="info-label">DESTINATION</div>
					<div class="info-value">%s</div>
				</div>
			</div>
		</div>

		<div class="info-card" style="padding-top: 10px;">
			<div class="info-title">ORDER MANIFEST</div>
			<table class="cart-table">
				<tbody>
					%s
					<tr class="totals-row">
						<td style="padding-top: 20px;">ITEMS SUBTOTAL</td>
						<td style="padding-top: 20px; text-align: right;">%s</td>
					</tr>
					<tr class="totals-row">
						<td>LOGISTICS (%s)</td>
						<td style="text-align: right;">%s</td>
					</tr>
					%s
					%s
					<tr class="grand-total">
						<td>TOTAL AMOUNT</td>
						<td style="text-align: right;">%s</td>
					</tr>
				</tbody>
			</table>
		</div>

		<div class="button-container">
			<a href="%s" class="button">TRACK SHIPMENT</a>
		</div>
		
		<p style="text-align: center; font-size: 13px; font-weight: 700;">TRANSACTION DATE: %s</p>
	`,
		mode,
		mainMessage,
		recipientName,
		contactInfo,
		addressBlock,
		itemsHTML,
		currency.FormatIDR(order.TotalAmount),
		order.CourierCompany,
		currency.FormatIDR(order.ShippingCost),
		m.renderDiscountRow(order.DiscountAmount),
		m.renderTaxRow(order.TotalTaxAmount),
		currency.FormatIDR(order.GrandTotal),
		trackingURL,
		order.CreatedAt.Format("02 JAN 2006 15:04 MST"))

	htmlBody := layoutTemplate(headerTitle, content)

	shortOrder := order.OrderNumber
	if len(shortOrder) > 8 {
		shortOrder = shortOrder[len(shortOrder)-8:]
	}

	subject := fmt.Sprintf("%s: Order #%s %s", subjectPrefix, shortOrder, mode)
	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("Zaza Orders <%s>", m.fromEmail),
		To:      []string{toEmail},
		Subject: subject,
		Html:    htmlBody,
	}

	if len(pdfBytes) > 0 {
		params.Attachments = []*resend.Attachment{
			{
				Content:  pdfBytes,
				Filename: fmt.Sprintf("Invoice_%s.pdf", order.OrderNumber),
			},
		}
	}

	resp, err := m.sendEmailWithCB(ctx, params)
	if err == nil && resp != nil {
		fmt.Printf("[MAILER SUCCESS] %s confirmation sent to %v (ID: %s)\n", mode, toEmail, resp.Id)
	}
	return err
}

func (m *ResendMailer) renderDiscountRow(amount float64) string {
	if amount <= 0 {
		return ""
	}
	return fmt.Sprintf(`
		<tr class="totals-row" style="color: #10b981;">
			<td>PROMO DISCOUNT</td>
			<td style="text-align: right;">-%s</td>
		</tr>
	`, currency.FormatIDR(amount))
}

func (m *ResendMailer) renderTaxRow(amount float64) string {
	if amount <= 0 {
		return ""
	}
	return fmt.Sprintf(`
		<tr class="totals-row" style="color: #f59e0b;">
			<td>APPLIED TAXES</td>
			<td style="text-align: right;">+%s</td>
		</tr>
	`, currency.FormatIDR(amount))
}

func (m *ResendMailer) SendPromo(ctx context.Context, toEmail, promoName, promoCode string) error {
	content := fmt.Sprintf(`
		<h2>Access Granted</h2>
		<p>PRIVATE PROMOTION: <strong>%s</strong></p>
		<p>VALUED CUSTOMER, APPLY THE FOLLOWING CREDENTIAL AT CHECKOUT TO REDEEM YOUR STATUS DISCOUNT.</p>
		<div style="text-align: center; margin: 40px 0; border: 2px dashed #000; padding: 30px;">
			<div style="font-family: 'Outfit', sans-serif; font-size: 36px; font-weight: 900; letter-spacing: 5px; color: #000;">
				%s
			</div>
		</div>
		<div class="button-container">
			<a href="#" class="button">REDEEM NOW</a>
		</div>
	`, promoName, promoCode)

	htmlBody := layoutTemplate("ZAZA STUDIO", content)

	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("Zaza Studio <%s>", m.fromEmail),
		To:      []string{toEmail},
		Subject: "ZAZA EXCLUSIVE: Your Access Code is Ready",
		Html:    htmlBody,
	}

	_, err := m.sendEmailWithCB(ctx, params)
	return err
}

func (m *ResendMailer) SendAccountDeactivated(ctx context.Context, toEmail, reason string) error {
	content := fmt.Sprintf(`
		<h2 style="color: #ef4444;">Access Suspended</h2>
		<p>VALUED CUSTOMER, WE ARE WRITING TO INFORM YOU THAT ACCESS TO THE ACCOUNT ASSOCIATED WITH <strong>%s</strong> HAS BEEN SUSPENDED BY OUR ADMINISTRATION TEAM.</p>
		<div class="info-card" style="border-left: 4px solid #ef4444;">
			<div class="info-title">REASON FOR DEACTIVATION</div>
			<p style="margin: 0; color: #111; font-weight: 700; text-transform: uppercase;">%s</p>
		</div>
		<p>IF YOU BELIEVE THIS IS AN ERROR OR WISH TO DISPUTE THIS ACTION, PLEASE CONTACT OUR COMPLIANCE DEPARTMENT IMMEDIATELY.</p>
		<div class="button-container">
			<a href="mailto:support@zaza.com" class="button">CONTACT SUPPORT</a>
		</div>
	`, toEmail, reason)

	htmlBody := layoutTemplate("ZAZA SECURITY", content)

	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("Zaza Security <%s>", m.fromEmail),
		To:      []string{toEmail},
		Subject: "URGENT: Account Access Suspended",
		Html:    htmlBody,
	}

	resp, err := m.sendEmailWithCB(ctx, params)
	if err == nil {
		fmt.Printf("[MAILER SUCCESS] %s email sent to %s. ID: %s\n", params.Subject, toEmail, resp.Id)
	}
	return err
}

func (m *ResendMailer) SendAccountDeactivatedSelf(ctx context.Context, toEmail string) error {
	content := fmt.Sprintf(`
		<h2>Account Deactivated</h2>
		<p>THIS IS A FORMAL CONFIRMATION THAT THE ACCOUNT ASSOCIATED WITH <strong>%s</strong> HAS BEEN DEACTIVATED AS PER YOUR RECENT REQUEST.</p>
		<p>YOUR PERSONAL DATA REMAINS SECURE WITHIN OUR ARCHIVES, BUT ALL ACTIVE ACCESS CREDENTIALS HAVE BEEN REVOKED. YOU WILL NO LONGER RECEIVE AUTOMATED COMMUNICATIONS FROM OUR MANIFEST SYSTEM.</p>
		<p>WE REGRET TO SEE YOU PART WAYS WITH THE ELITE RETAIL EXPERIENCE. SHOULD YOU WISH TO REACTIVATE YOUR STATUS IN THE FUTURE, PLEASE REACH OUT TO OUR SUPPORT TEAM.</p>
		<div class="button-container">
			<a href="https://zazastudio.com" class="button">VISIT STORE</a>
		</div>
	`, toEmail)

	htmlBody := layoutTemplate("ZAZA STUDIO", content)

	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("Zaza Studio <%s>", m.fromEmail),
		To:      []string{toEmail},
		Subject: "ZAZA: Account Deactivation Confirmation",
		Html:    htmlBody,
	}

	resp, err := m.sendEmailWithCB(ctx, params)
	if err == nil {
		fmt.Printf("[MAILER SUCCESS] Self deactivation email sent to %s. ID: %s\n", toEmail, resp.Id)
	}
	return err
}

func (m *ResendMailer) SendAccountReactivated(ctx context.Context, toEmail string) error {
	content := fmt.Sprintf(`
		<h2 style="color: #22c55e;">Access Restored</h2>
		<p>WE ARE PLEASED TO INFORM YOU THAT THE ACCOUNT ASSOCIATED WITH <strong>%s</strong> HAS BEEN REACTIVATED BY OUR ADMINISTRATION TEAM.</p>
		<p>YOUR FULL ACCESS TO THE ELITE RETAIL MANIFEST SYSTEM HAS BEEN RESTORED. YOU MAY NOW LOG IN USING YOUR EXISTING CREDENTIALS.</p>
		<div class="button-container">
			<a href="https://zazastudio.com/login" class="button">ACCESS MANIFEST</a>
		</div>
		<p>THANK YOU FOR YOUR CONTINUED PARTNERSHIP WITH ZAZA STUDIO.</p>
	`, toEmail)

	htmlBody := layoutTemplate("ZAZA SECURITY", content)

	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("Zaza Security <%s>", m.fromEmail),
		To:      []string{toEmail},
		Subject: "ZAZA: Account Access Restored",
		Html:    htmlBody,
	}

	resp, err := m.sendEmailWithCB(ctx, params)
	if err == nil {
		fmt.Printf("[MAILER SUCCESS] Reactivation email sent to %s. ID: %s\n", toEmail, resp.Id)
	}
	return err
}

func (m *ResendMailer) SendOTP(ctx context.Context, toEmail, otpCode string) error {
	content := fmt.Sprintf(`
		<h2>Security Protocol</h2>
		<p>WE RECEIVED A REQUEST TO AUTHORIZE AN ACTION ON THE ACCOUNT ASSOCIATED WITH <strong>%s</strong>.</p>
		<p>PLEASE ENTER THE FOLLOWING ONE-TIME PASSWORD (OTP) INTO THE MANIFEST LOGON INTERFACE:</p>
		<div class="info-card" style="text-align: center; background-color: #000; color: #fff;">
			<div class="info-title" style="color: #666; border-bottom: 1px solid #222; padding-bottom: 8px; margin-bottom: 20px;">SECURITY TOKEN</div>
			<div style="font-size: 32px; font-weight: 900; letter-spacing: 12px; padding: 10px 0; font-family: 'Outfit', sans-serif;">%s</div>
		</div>
		<p style="text-align: center; font-size: 11px; color: #999; margin-top: 20px;">THIS TOKEN WILL EXPIRE IN 15 MINUTES. IF THIS WAS NOT INITIATED BY YOU, PLEASE DISREGARD THIS MESSAGE.</p>
	`, toEmail, otpCode)

	htmlBody := layoutTemplate("ZAZA SECURITY", content)

	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("Zaza Security <%s>", m.fromEmail),
		To:      []string{toEmail},
		Subject: "SECURE ACCESS: Authorization Required",
		Html:    htmlBody,
	}

	resp, err := m.sendEmailWithCB(ctx, params)
	if err == nil {
		fmt.Printf("[MAILER SUCCESS] OTP sent to %s. ID: %s\n", toEmail, resp.Id)
	}
	return err
}

func (m *ResendMailer) SendBroadcast(ctx context.Context, toEmail, title, content string) error {
	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("Zaza Broadcast <%s>", m.fromEmail),
		To:      []string{toEmail},
		Subject: title,
		Html:    layoutTemplate("ZAZA STUDIO", fmt.Sprintf("<h2>%s</h2><div>%s</div>", title, content)),
	}

	_, err := m.sendEmailWithCB(ctx, params)
	return err
}

func (m *ResendMailer) SendRefundSuccessEmail(ctx context.Context, toEmail string, data RefundEmailData) error {
	subject := fmt.Sprintf("Zaza E-Commerce - Refund Successful #%s", data.OrderNumber)
	
	// Create rich HTML body mimicking the template
	html := fmt.Sprintf(`
		<div style="font-family: 'Inter', sans-serif; max-width: 600px; margin: 20px auto; background: #fff; padding: 40px; border: 1px solid #eee; border-radius: 8px;">
			<div style="text-align: center; margin-bottom: 30px;">
				<h2 style="font-size: 24px; font-weight: 900; letter-spacing: -1px; text-transform: uppercase; color: #000;">ZAZA<span style="color: #D00027;">.</span></h2>
			</div>
			<div style="text-align: center; margin-bottom: 20px;">
				<div style="display: inline-block; padding: 6px 12px; background: #e6fffa; color: #2c7a7b; font-size: 12px; font-weight: 700; border-radius: 4px; text-transform: uppercase;">Refund Processed</div>
				<h1 style="font-size: 20px; font-weight: 800; margin-top: 15px;">Refund Berhasil Dikembalikan</h1>
				<p style="font-size: 14px; color: #666;">Halo %s, dana untuk pesanan <b>#%s</b> telah berhasil kami kembalikan ke metode pembayaran asli Anda.</p>
			</div>
			<div style="margin: 30px 0; border-top: 1px dashed #eee; border-bottom: 1px dashed #eee; padding: 20px 0;">
				<div style="display: flex; justify-content: space-between; margin-bottom: 8px; font-size: 14px;">
					<span>Total Pesanan Matched</span>
					<span>IDR %s</span>
				</div>
				<div style="display: flex; justify-content: space-between; margin-bottom: 8px; font-size: 14px;">
					<span>Pajak (Original)</span>
					<span>IDR %s</span>
				</div>
				<div style="display: flex; justify-content: space-between; margin-bottom: 8px; font-size: 14px; color: #D00027;">
					<span>Biaya Admin (Dipotong)</span>
					<span>- IDR %s</span>
				</div>
				<div style="display: flex; justify-content: space-between; margin-top: 15px; padding-top: 15px; border-top: 1px solid #eee; font-weight: 800; font-size: 16px; color: #000;">
					<span>Dana Dikembalikan</span>
					<span>IDR %s</span>
				</div>
			</div>
			<p style="font-size: 12px; font-style: italic; color: #888;">Note: Dana akan masuk ke rekening Anda dalam 1-5 hari kerja.</p>
			<div style="text-align: center; margin-top: 40px; font-size: 12px; color: #999;">&copy; 2026 ZAZA Global Retail. Authorized Dealer.</div>
		</div>
	`, data.UserName, data.OrderNumber, data.OrderTotal, data.TaxAmount, data.AdminFee, data.NetRefund)

	params := &resend.SendEmailRequest{
		From:    m.fromEmail,
		To:      []string{toEmail},
		Subject: subject,
		Html:    html,
	}

	_, err := m.sendEmailWithCB(ctx, params)
	return err
}
func (m *ResendMailer) SendOrderUpdate(ctx context.Context, toEmail string, order *entity.Order, status, message string) error {
	headerTitle := "ORDER UPDATE"
	subjectPrefix := "ZAZA UPDATE"

	if status == "PACKING" {
		headerTitle = "ORDER PACKING"
		subjectPrefix = "ZAZA PACKING"
	}

	content := fmt.Sprintf(`
		<h2>Order Status: %s</h2>
		<p>%s</p>
		
		<div class="info-card">
			<div class="info-title">ORDER DETAILS</div>
			<div class="info-grid">
				<div class="info-item">
					<div class="info-label">ORDER NUMBER</div>
					<div class="info-value">#%s</div>
				</div>
				<div class="info-item">
					<div class="info-label">STATUS</div>
					<div class="info-value" style="color: #D00027; font-weight: 700;">%s</div>
				</div>
			</div>
		</div>

		<div class="info-card" style="padding-top: 10px;">
			<div class="info-title">ITEMS SUMMARY</div>
			<div style="font-size: 14px; margin-bottom: 10px;">
				Total Items: %d
			</div>
			<div style="font-size: 14px; font-weight: 700;">
				Courier: %s / %s
			</div>
		</div>

		<p style="font-size: 14px; line-height: 1.6; margin-top: 20px;">
			We are working hard to get your order ready for shipment. You will receive another notification once your package has been handed over to the courier.
		</p>

		<div class="button-container">
			<a href="https://zaza-test-client.vercel.app/track/%s?email=%s" class="button">VIEW ORDER STATUS</a>
		</div>
	`,
		status,
		message,
		order.OrderNumber,
		status,
		len(order.Items),
		order.CourierCompany,
		order.CourierType,
		order.OrderNumber,
		toEmail,
	)

	htmlBody := layoutTemplate(headerTitle, content)

	shortOrder := order.OrderNumber
	if len(shortOrder) > 8 {
		shortOrder = shortOrder[len(shortOrder)-8:]
	}

	subject := fmt.Sprintf("%s: Order #%s is now %s", subjectPrefix, shortOrder, status)
	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("Zaza Updates <%s>", m.fromEmail),
		To:      []string{toEmail},
		Subject: subject,
		Html:    htmlBody,
	}

	resp, err := m.sendEmailWithCB(ctx, params)
	if err == nil && resp != nil {
		fmt.Printf("[MAILER SUCCESS] %s notification sent to %v (ID: %s)\n", status, toEmail, resp.Id)
	}

	return err
}

func (m *ResendMailer) SendRaw(ctx context.Context, toEmail, subject, body string) error {
	params := &resend.SendEmailRequest{
		From:    m.fromEmail,
		To:      []string{toEmail},
		Subject: subject,
		Html:    layoutTemplate("ZAZA NOTIFICATION", body),
	}
	_, err := m.sendEmailWithCB(ctx, params)
	return err
}
