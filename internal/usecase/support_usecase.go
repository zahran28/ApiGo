package usecase

import (
	"context"
	"fmt"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/mailer"
)

type supportUsecase struct {
	repo   repository.SupportRepository
	mailer mailer.EmailSender
}

func NewSupportUsecase(repo repository.SupportRepository, mailer mailer.EmailSender) usecase.SupportUsecase {
	return &supportUsecase{repo: repo, mailer: mailer}
}

func (u *supportUsecase) SubmitMessage(ctx context.Context, msg *entity.SupportMessage) error {
	return u.repo.Create(ctx, msg)
}

func (u *supportUsecase) GetAllMessages(ctx context.Context, page, limit int, status string) ([]entity.SupportMessage, int64, error) {
	return u.repo.FindAll(ctx, page, limit, status)
}

// ResolveMessage menandai tiket sebagai selesai.
// Validasi: setidaknya salah satu dari replied_via_email atau replied_via_wa harus true.
func (u *supportUsecase) ResolveMessage(ctx context.Context, id int64) error {
	msg, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if !msg.RepliedViaEmail && !msg.RepliedViaWA {
		return apperror.WithMessage(apperror.ErrBadRequest, "Tiket belum boleh ditutup: belum ada balasan via Email maupun WhatsApp.")
	}

	return u.repo.UpdateStatus(ctx, id, "RESOLVED")
}

// ReplyMessage mengirim email balasan ke pelanggan dan menandai replied_via_email=true.
// Tiket TIDAK otomatis di-Resolve — staff harus menekan "Tandai Selesai" secara manual.
func (u *supportUsecase) ReplyMessage(ctx context.Context, id int64, reply string) error {
	// 1. Get message details
	msg, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// 2. Send email via Resend
	subject := fmt.Sprintf("Re: %s", msg.Subject)
	if msg.Subject == "" {
		subject = "Tanggapan Support ZAZA Studio"
	}

	body := fmt.Sprintf(`
		<h3>Halo %s,</h3>
		<p>Terima kasih telah menghubungi ZAZA Studio Support.</p>
		<p>Berikut adalah tanggapan kami mengenai pesan Anda:</p>
		<div style="padding: 15px; background: #f8fafc; border-left: 4px solid #D00027; margin: 20px 0;">
			%s
		</div>
		<p>Jika ada pertanyaan lebih lanjut, jangan ragu untuk membalas email ini.</p>
		<br>
		<p>Salam hangat,<br><b>Team Support ZAZA Studio</b></p>
	`, msg.Name, reply)

	if err := u.mailer.SendRaw(ctx, msg.Email, subject, body); err != nil {
		return err
	}

	// 3. Tandai replied_via_email=true DAN Resolve otomatis (Audit #1)
	if err := u.repo.MarkReplied(ctx, id, "email"); err != nil {
		return err
	}
	return u.repo.UpdateStatus(ctx, id, "RESOLVED")
}

func (u *supportUsecase) ClaimMessage(ctx context.Context, id int64, staffID int64) error {
	return u.repo.Claim(ctx, id, staffID)
}

func (u *supportUsecase) UnclaimMessage(ctx context.Context, id int64) error {
	return u.repo.Unclaim(ctx, id)
}

func (u *supportUsecase) MarkReplied(ctx context.Context, id int64, method string) error {
	return u.repo.MarkReplied(ctx, id, method)
}

func (u *supportUsecase) UpdateInternalNotes(ctx context.Context, id int64, notes string) error {
	return u.repo.UpdateInternalNotes(ctx, id, notes)
}
