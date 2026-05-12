package mailer

import (
	"context"
	"fmt"
	"io"

	"gopkg.in/gomail.v2"
)

type Mailer struct {
	Host     string
	Port     int
	Email    string
	Password string
}

func NewMailer(host string, port int, email, password string) *Mailer {
	return &Mailer{
		Host:     host,
		Port:     port,
		Email:    email,
		Password: password,
	}
}

func (m *Mailer) SendOTP(toEmail string, otpCode string) error {
	msg := gomail.NewMessage()
	msg.SetHeader("From", m.Email)
	msg.SetHeader("To", toEmail)
	msg.SetHeader("Subject", "Zaza E-Commerce - Kode OTP Reset Password")

	// Template body email sederhana (Bisa lo percantik pake HTML nanti)
	body := fmt.Sprintf(`
		<h3>Halo Admin/Staff,</h3>
		<p>Kami menerima permintaan untuk reset password akun Anda.</p>
		<p>Kode OTP Anda adalah: <b>%s</b></p>
		<p>Kode ini berlaku selama 15 menit. Jangan berikan kode ini kepada siapapun.</p>
		<br>
		<p>Salam,<br>Zaza Team</p>
	`, otpCode)

	msg.SetBody("text/html", body)

	d := gomail.NewDialer(m.Host, m.Port, m.Email, m.Password)

	// Kirim email
	if err := d.DialAndSend(msg); err != nil {
		return err
	}
	return nil
}

func (m *Mailer) SendOrderConfirmation(toEmail string, orderNumber string, trackingURL string, pdfBytes []byte) error {
	msg := gomail.NewMessage()
	msg.SetHeader("From", m.Email)
	msg.SetHeader("To", toEmail)
	msg.SetHeader("Subject", fmt.Sprintf("Zaza E-Commerce - Order Confirmation #%s", orderNumber))

	body := fmt.Sprintf(`
		<h3>Payment Successful!</h3>
		<p>Thank you for your order.</p>
		<p>Your order number is: <b>%s</b></p>
		<p>You can track your order status here: <a href="%s">%s</a></p>
		<br>
		<p>Best Regards,<br>Zaza Team</p>
	`, orderNumber, trackingURL, trackingURL)

	msg.SetBody("text/html", body)

	if len(pdfBytes) > 0 {
		filename := fmt.Sprintf("Invoice_%s.pdf", orderNumber)
		msg.Attach(filename, gomail.SetCopyFunc(func(w io.Writer) error {
			_, err := w.Write(pdfBytes)
			return err
		}))
	}

	d := gomail.NewDialer(m.Host, m.Port, m.Email, m.Password)
	return d.DialAndSend(msg)
}

func (m *Mailer) SendOrderDeliveredEmail(toEmail string, orderNumber string, reviewLinks map[string]string) error {
	msg := gomail.NewMessage()
	msg.SetHeader("From", m.Email)
	msg.SetHeader("To", toEmail)
	msg.SetHeader("Subject", fmt.Sprintf("Zaza E-Commerce - Your Order #%s has been Delivered!", orderNumber))

	body := fmt.Sprintf(`
		<h3>Your Order has been Delivered!</h3>
		<p>Thank you for shopping with us.</p>
		<p>Please leave a review for the items you purchased:</p>
		<ul>
	`)

	for name, link := range reviewLinks {
		body += fmt.Sprintf(`<li><a href="%s">%s</a></li>`, link, name)
	}

	body += `</ul><br><p>Best Regards,<br>Zaza Team</p>`

	msg.SetBody("text/html", body)

	d := gomail.NewDialer(m.Host, m.Port, m.Email, m.Password)
	return d.DialAndSend(msg)
}

type RefundEmailData struct {
	UserName    string
	OrderNumber string
	OrderTotal  string
	TaxAmount   string
	AdminFee    string
	NetRefund   string
}

func (m *Mailer) SendRefundSuccessEmail(toEmail string, data RefundEmailData) error {
	msg := gomail.NewMessage()
	msg.SetHeader("From", m.Email)
	msg.SetHeader("To", toEmail)
	msg.SetHeader("Subject", fmt.Sprintf("Zaza E-Commerce - Refund Successful #%s", data.OrderNumber))

	// In a real scenario, we'd use html/template to parse the .html file
	// For this simulation, I'll use a string body that mimics the template structure
	body := fmt.Sprintf(`
		<div style="font-family: sans-serif; max-width: 600px; margin: auto; padding: 20px; border: 1px solid #eee;">
			<h2 style="color: #D00027;">Refund Successful</h2>
			<p>Hello %s, your refund for order <b>#%s</b> has been processed.</p>
			<hr/>
			<div style="display: flex; justify-content: space-between; margin: 10px 0;">
				<span>Original Total:</span> <b>IDR %s</b>
			</div>
			<div style="display: flex; justify-content: space-between; margin: 10px 0;">
				<span>Taxes:</span> <b>IDR %s</b>
			</div>
			<div style="display: flex; justify-content: space-between; margin: 10px 0; color: #D00027;">
				<span>Admin Fee (Deducted):</span> <b>- IDR %s</b>
			</div>
			<div style="display: flex; justify-content: space-between; margin: 10px 0; font-size: 1.2em; font-weight: bold;">
				<span>Amount Returned:</span> <b>IDR %s</b>
			</div>
			<p style="font-size: 0.8em; color: #666; margin-top: 20px;">The funds will be returned to your original payment method within 1-5 business days.</p>
		</div>
	`, data.UserName, data.OrderNumber, data.OrderTotal, data.TaxAmount, data.AdminFee, data.NetRefund)

	msg.SetBody("text/html", body)

	d := gomail.NewDialer(m.Host, m.Port, m.Email, m.Password)
	return d.DialAndSend(msg)
}

func (m *Mailer) SendRaw(ctx context.Context, toEmail, subject, body string) error {
	msg := gomail.NewMessage()
	msg.SetHeader("From", m.Email)
	msg.SetHeader("To", toEmail)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", body)

	d := gomail.NewDialer(m.Host, m.Port, m.Email, m.Password)
	return d.DialAndSend(msg)
}
