package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/mailer"
)

type broadcastUsecase struct {
	broadcastRepo repository.BroadcastRepository
	templateRepo  repository.BroadcastTemplateRepository
	authRepo       repository.AuthRepository
	newsletterRepo repository.NewsletterRepository
	mailer         mailer.EmailSender
}

func NewBroadcastUsecase(
	broadcastRepo repository.BroadcastRepository,
	templateRepo repository.BroadcastTemplateRepository,
	authRepo repository.AuthRepository,
	newsletterRepo repository.NewsletterRepository,
	mailer mailer.EmailSender,
) usecase.BroadcastUsecase {
	return &broadcastUsecase{
		broadcastRepo:  broadcastRepo,
		templateRepo:   templateRepo,
		authRepo:       authRepo,
		newsletterRepo: newsletterRepo,
		mailer:         mailer,
	}
}

func (u *broadcastUsecase) CreateAndSend(ctx context.Context, userID int64, req *usecase.CreateBroadcastRequest) (*entity.BroadcastCampaign, error) {
	// 0. Basic Validation (Safety)
	if req.Message == "" && req.TemplateID == nil {
		return nil, fmt.Errorf("message or template_id is required")
	}

	// 1. Get Target Users
	var filter map[string]interface{}
	if req.TargetAudience == entity.TargetAudienceSegment {
		filter = req.SegmentFilter
	}
	
	users, err := u.authRepo.GetUsersByFilter(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get target users: %w", err)
	}

	// 1.1 Add Newsletter Subscribers if no specific filter (or if they match general segment)
	// Usually broadcasts are for everyone.
	if len(filter) == 0 {
		subs, err := u.newsletterRepo.FindAllActive(ctx)
		if err == nil {
			// Convert subscribers to User-like objects for broadcasting
			emailMap := make(map[string]bool)
			for _, user := range users {
				emailMap[strings.ToLower(user.Email)] = true
			}

			for _, sub := range subs {
				email := strings.ToLower(sub.Email)
				if !emailMap[email] {
					users = append(users, entity.User{
						Email: sub.Email,
						Name:  "Subscriber", // Fallback name
					})
					emailMap[email] = true
				}
			}
		}
	}

	segmentJSON, _ := json.Marshal(req.SegmentFilter)

	// 2. Create Campaign
	campaign := &entity.BroadcastCampaign{
		ID:             uuid.New(),
		Title:          req.Title,
		Message:        req.Message,
		Type:           req.Type,
		TargetAudience: req.TargetAudience,
		SegmentFilter:  segmentJSON,
		Status:         entity.BroadcastStatusDraft,
		TotalTarget:    len(users),
		TemplateID:     req.TemplateID,
		IsHTML:         req.IsHTML,
		CreatedBy:      userID,
	}

	if err := u.broadcastRepo.CreateCampaign(ctx, campaign); err != nil {
		log.Printf("[BROADCAST] failed to create campaign: %v", err)
		return nil, fmt.Errorf("failed to create campaign: %w", err)
	}

	log.Printf("[BROADCAST] Created campaign %s with %d target users", campaign.ID, len(users))

	// 3. Create Recipients (Bulk)
	recipients := make([]entity.BroadcastRecipient, len(users))
	for i, user := range users {
		var uidPtr *int64
		if user.ID != 0 {
			uid := user.ID
			uidPtr = &uid
		}

		recipients[i] = entity.BroadcastRecipient{
			ID:         uuid.New(),
			CampaignID: campaign.ID,
			UserID:     uidPtr,
			Email:      user.Email,
			Status:     entity.RecipientStatusPending,
		}
	}

	if err := u.broadcastRepo.CreateRecipients(ctx, recipients); err != nil {
		log.Printf("[BROADCAST] failed to create recipients: %v", err)
		return nil, fmt.Errorf("failed to create recipients: %w", err)
	}

	// 4. Trigger Async Sending
	log.Printf("[BROADCAST] Starting async process for campaign %s", campaign.ID)
	go u.processBroadcast(campaign.ID, users, recipients)

	return campaign, nil
}

func (u *broadcastUsecase) processBroadcast(campaignID uuid.UUID, users []entity.User, recipients []entity.BroadcastRecipient) {
	ctx := context.Background()
	
	// Update status to sending
	u.broadcastRepo.UpdateCampaignStatus(ctx, campaignID, entity.BroadcastStatusSending)

	campaign, err := u.broadcastRepo.GetCampaignByID(ctx, campaignID)
	if err != nil {
		log.Printf("[BROADCAST] failed to get campaign %s: %v", campaignID, err)
		return
	}

	successCount := 0
	failCount := 0

	for i, user := range users {
		recipient := recipients[i]
		
		message := campaign.Message
		if campaign.TemplateID != nil {
			template, err := u.templateRepo.GetByID(ctx, *campaign.TemplateID)
			if err == nil && template != nil {
				message = u.replacePlaceholders(template.HTMLContent, user)
			}
		} else if campaign.IsHTML {
			message = u.replacePlaceholders(message, user)
		}

		err := u.mailer.SendBroadcast(ctx, recipient.Email, campaign.Title, message)
		
		if err != nil {
			log.Printf("[BROADCAST] failed to send to %s: %v", user.Email, err)
			u.broadcastRepo.UpdateRecipientStatus(ctx, recipient.ID, entity.RecipientStatusFailed, err.Error())
			failCount++
		} else {
			u.broadcastRepo.UpdateRecipientStatus(ctx, recipient.ID, entity.RecipientStatusSent, "")
			successCount++
		}

		// Update campaign counters periodically or every step (for real-time feel)
		campaign.TotalSent = successCount
		campaign.TotalFailed = failCount
		u.broadcastRepo.UpdateCampaign(ctx, campaign)
		
		// Optional: add small delay to prevent rate limiting
		time.Sleep(500 * time.Millisecond)
	}

	finalStatus := entity.BroadcastStatusSent
	if successCount == 0 && len(users) > 0 {
		finalStatus = entity.BroadcastStatusFailed
	}

	now := time.Now()
	campaign.Status = finalStatus
	campaign.SentAt = &now
	u.broadcastRepo.UpdateCampaign(ctx, campaign)
	
	log.Printf("[BROADCAST] finished campaign %s: %d sent, %d failed", campaignID, successCount, failCount)
}

func (u *broadcastUsecase) GetBroadcast(ctx context.Context, id uuid.UUID) (*entity.BroadcastCampaign, error) {
	return u.broadcastRepo.GetCampaignByID(ctx, id)
}

func (u *broadcastUsecase) ListBroadcasts(ctx context.Context, limit, page int) ([]entity.BroadcastCampaign, int64, error) {
	offset := (page - 1) * limit
	return u.broadcastRepo.ListCampaigns(ctx, limit, offset)
}

func (u *broadcastUsecase) GetRecipients(ctx context.Context, id uuid.UUID, limit, page int) ([]entity.BroadcastRecipient, int64, error) {
	offset := (page - 1) * limit
	return u.broadcastRepo.ListRecipientsByCampaign(ctx, id, limit, offset)
}

func (u *broadcastUsecase) replacePlaceholders(content string, user entity.User) string {
	// Simple placeholder replacement. For production, consider using html/template.
	replacer := map[string]string{
		"{{User_Name}}":     user.Name,
		"{{User_Email}}":    user.Email,
		"{{Discount_Code}}": "ZAZA" + time.Now().Format("2006"), // Example dynamic code
	}

	result := content
	for k, v := range replacer {
		result = replaceAll(result, k, v)
	}
	return result
}

func replaceAll(s, old, new string) string {
	return strings.ReplaceAll(s, old, new)
}
