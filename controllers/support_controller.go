package controllers

import (
	"fmt"
	"math"
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetMyTickets(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	var tickets []models.UserTicket
	query := db

	// If user is not admin or moderator, only show their tickets
	if user.Role != constants.ROLE_ADMIN && user.Role != constants.ROLE_MODERATOR {
		query = query.Where("user_id = ?", user.ID)
	}

	// Preload messages for each ticket
	if err := query.Preload("Messages").Order("created_at DESC").Find(&tickets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Set time_ago for each ticket and its messages
	for i := range tickets {
		tickets[i].TimeAgo = helpers.GetTimeAgo(c, tickets[i].CreatedAt)
		
		// Set time_ago for each message in the ticket
		for j := range tickets[i].Messages {
			tickets[i].Messages[j].TimeAgo = helpers.GetTimeAgo(c, tickets[i].Messages[j].CreatedAt)
		}
	}

	c.JSON(http.StatusOK, gin.H{"tickets": tickets})
}

func CreateTicket(c *gin.Context, db *gorm.DB) {
	var req struct {
		Topic   uint8    `json:"topic" binding:"required"`
		Message string   `json:"message" binding:"required"`
		ImgURLs string `json:"img_urls"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get the authenticated user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Check if user has reached the maximum number of open tickets (2)
	var openTicketsCount int64
	if err := db.Model(&models.UserTicket{}).
		Where("user_id = ? AND status != ?", user.ID, constants.USER_TICKET_STATUS_CLOSED).
		Count(&openTicketsCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	if openTicketsCount >= 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "support.maxTicketsReached")})
		return
	}

	// Start a transaction
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Defer transaction handling
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create the new ticket
	newTicket := models.UserTicket{
		UserID:  user.ID,
		Topic:   req.Topic,
		ImgURLs: req.ImgURLs,
		// Status defaults to 1 (Open/New) as per model definition
	}

	// Save the ticket to the database
	if err := tx.Create(&newTicket).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Create the initial message for the ticket
	initialMessage := models.UserTicketMessage{
		UserID:   user.ID,
		UserName: user.Name,
		Message:  req.Message,
		TicketID: newTicket.ID,
	}

	// Save the initial message
	if err := tx.Create(&initialMessage).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	helpers.SendMessageToModeratorsAndAdmins(tx, helpers.GetLocalizedMessage(c, "support.ticketCreatedTitle"), fmt.Sprintf(helpers.GetLocalizedMessage(c, "support.ticketCreatedMessage"), user.Name))

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": helpers.GetLocalizedMessage(c, "support.ticketCreated")})
}

func AnswerTicket(c *gin.Context, db *gorm.DB) {
	var req struct {
		TicketID uint   `json:"ticket_id" binding:"required"`
		Message  string `json:"message" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get the authenticated user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Start a transaction
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Defer transaction handling
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Verify ticket exists
	var ticket models.UserTicket
	if err := tx.First(&ticket, req.TicketID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.ticketNotFound")})
		return
	}

	// Check if user is either the ticket creator or has admin/moderator role
	if user.ID != ticket.UserID && user.Role != constants.ROLE_ADMIN && user.Role != constants.ROLE_MODERATOR {
		tx.Rollback()
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Create the new message
	newMessage := models.UserTicketMessage{
		UserID:   user.ID,
		UserName: user.Name,
		Message:  req.Message,
		TicketID: ticket.ID,
	}

	// Save the message
	if err := tx.Create(&newMessage).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// If the responder is an admin or moderator, set ticket status to ANSWERED
	if user.Role == constants.ROLE_ADMIN || user.Role == constants.ROLE_MODERATOR {
		ticket.Status = constants.USER_TICKET_STATUS_ANSWERED
		if err := tx.Save(&ticket).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}

		// Send notification to ticket creator
		title := helpers.GetLocalizedMessage(c, "support.ticketAnsweredTitle")
		message := fmt.Sprintf(helpers.GetLocalizedMessage(c, "support.ticketAnsweredMessage"), user.Name)
		if err := helpers.SendMessageToUser(tx, ticket.UserID, title, message, user.ID, user.Name); err != nil {
			// Log the error but don't fail the transaction
			fmt.Printf("Failed to send notification to user %d: %v\n", ticket.UserID, err)
		}
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": helpers.GetLocalizedMessage(c, "support.messageSent")})
}

func ChangeTicketStatus(c *gin.Context, db *gorm.DB) {
	var req struct {
		TicketID uint   `json:"ticket_id" binding:"required"`
		Status   uint8  `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get the authenticated user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Check if user has admin or moderator role
	if user.Role != constants.ROLE_ADMIN && user.Role != constants.ROLE_MODERATOR {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Start a transaction
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Defer transaction handling
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Verify ticket exists
	var ticket models.UserTicket
	if err := tx.First(&ticket, req.TicketID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.ticketNotFound")})
		return
	}

	// Update ticket status
	ticket.Status = req.Status
	if err := tx.Save(&ticket).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "support.statusChanged")})
}

func GetAllReports(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	if user.Role != constants.ROLE_ADMIN && user.Role != constants.ROLE_MODERATOR {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	var reports []models.Report	
	if err := db.Find(&reports).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Create a response with userName for each report
	type ReportWithUser struct {
		models.Report
		UserName           string `json:"user_name"`
		ReportingUserName  string `json:"reporting_user_name"`
		CreatedAtAgo       string `json:"created_at_ago"`
	}

	reportsWithUsers := make([]ReportWithUser, 0, len(reports))
	
	for _, report := range reports {
		reportWithUser := ReportWithUser{
			Report:            report,
			UserName:          "",
			ReportingUserName: "",
			CreatedAtAgo:      helpers.GetTimeAgo(c, report.CreatedAt),
		}
		
		// Get reported user's name
		reportedUser, err := helpers.GetUserByID(report.UserID, db)
		if err == nil {
			reportWithUser.UserName = reportedUser.Name
		}
		
		// Get reporting user's name
		if report.ReportingUserID > 0 {
			reportingUser, err := helpers.GetUserByID(report.ReportingUserID, db)
			if err == nil {
				reportWithUser.ReportingUserName = reportingUser.Name
			}
		}
		
		reportsWithUsers = append(reportsWithUsers, reportWithUser)
	}

	c.JSON(http.StatusOK, gin.H{"reports": reportsWithUsers})
}

func CreateReport(c *gin.Context, db *gorm.DB) {
	var req struct {
		Type uint8 `json:"type" binding:"required"`
		Content string `json:"content" binding:"required"`
		ReportedUserID uint `json:"reported_user_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Check for existing report with same type, content and reported user
	var existingReport models.Report
	if err := db.Where("type = ? AND content = ? AND user_id = ? AND status = ?", 
		req.Type, req.Content, req.ReportedUserID, 0).First(&existingReport).Error; err == nil {
		// Report already exists
		c.JSON(http.StatusConflict, gin.H{"error": helpers.GetLocalizedMessage(c, "support.reportAlreadyExists")})
		return
	} else if err != gorm.ErrRecordNotFound {
		// Database error
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	report := models.Report{
		UserID: req.ReportedUserID,
		ReportingUserID: user.ID,
		Type: req.Type,
		Content: req.Content,
	}

	if err := db.Create(&report).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "support.reportCreated")})
}

func TakeActionOnReport(c *gin.Context, db *gorm.DB) {
	var req struct {
		ReportID uint `json:"report_id" binding:"required"`
		Action   uint8 `json:"action" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}
	
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}
	
	if user.Role != constants.ROLE_ADMIN && user.Role != constants.ROLE_MODERATOR {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	var report models.Report
	if err := db.First(&report, req.ReportID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.reportNotFound")})
		return
	}
	
	switch req.Action {
	case constants.REPORT_ACTION_BAN:
		report.Status = constants.REPORT_ACTION_BAN
	case constants.REPORT_ACTION_IGNORE:
		report.Status = constants.REPORT_ACTION_IGNORE
	}

	if report.Status == constants.REPORT_ACTION_BAN {
		baseBanDuration := 2 // hours
		finalBanDuration := baseBanDuration
		reportedUser, err := helpers.GetUserByID(report.UserID, db)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "common.userNotFound")})
			return
		}

		var userBan models.UserBan
		err = db.Where("user_id = ?", reportedUser.ID).First(&userBan).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				// Create new ban record if it doesn't exist
				userBan = models.UserBan{
					UserID: reportedUser.ID,
				}
				if err := db.Create(&userBan).Error; err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
					return
				}
			} else {
				// Handle other database errors
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
				return
			}
		}

		// Variables for notification
		banTitle := helpers.GetLocalizedMessage(c, "support.banTitle")
		var banReason string
		var banUntil time.Time

		switch report.Type {
		case constants.REPORT_TYPE_NICKNAME:
			reportedUser.Name = helpers.GenerateRandomUsername(12)
			finalBanDuration += int(userBan.NicknameBanBonus)
			banUntil = time.Now().Add(time.Duration(finalBanDuration) * time.Hour)
			userBan.NicknameBanUntil = &banUntil
			banReason = helpers.GetLocalizedMessage(c, "support.banReason.nicknameBan")
			
			// Send notification to user
			remainingHours := math.Ceil(banUntil.Sub(time.Now()).Hours())
			message := fmt.Sprintf(helpers.GetLocalizedMessage(c, "support.bannedFor"), remainingHours, banReason)
			if err := helpers.SendMessageToUser(db, reportedUser.ID, banTitle, message); err != nil {
				fmt.Printf("Failed to send nickname ban notification to user %d: %v\n", reportedUser.ID, err)
			}

		case constants.REPORT_TYPE_PROFILE_IMAGE:
			reportedUser.ImgURL = ""
			finalBanDuration += int(userBan.ProfileImageBanBonus)
			banUntil = time.Now().Add(time.Duration(finalBanDuration) * time.Hour)
			userBan.ProfileImageBanUntil = &banUntil
			banReason = helpers.GetLocalizedMessage(c, "support.banReason.profileImageBan")
			
			// Send notification to user
			remainingHours := math.Ceil(banUntil.Sub(time.Now()).Hours())
			message := fmt.Sprintf(helpers.GetLocalizedMessage(c, "support.bannedFor"), remainingHours, banReason)
			if err := helpers.SendMessageToUser(db, reportedUser.ID, banTitle, message); err != nil {
				fmt.Printf("Failed to send profile image ban notification to user %d: %v\n", reportedUser.ID, err)
			}

		case constants.REPORT_TYPE_MESSAGE:
			finalBanDuration += int(userBan.CommunicationBanBonus)
			banUntil = time.Now().Add(time.Duration(finalBanDuration) * time.Hour)
			userBan.CommunicationBanUntil = &banUntil
			banReason = helpers.GetLocalizedMessage(c, "support.banReason.messageBan")
			
			// Send notification to user
			remainingHours := math.Ceil(banUntil.Sub(time.Now()).Hours())
			message := fmt.Sprintf(helpers.GetLocalizedMessage(c, "support.bannedFor"), remainingHours, banReason)
			if err := helpers.SendMessageToUser(db, reportedUser.ID, banTitle, message); err != nil {
				fmt.Printf("Failed to send message ban notification to user %d: %v\n", reportedUser.ID, err)
			}

		case constants.REPORT_TYPE_GANG_IMAGE:
			// Get the gang
			var gang models.Gang
			if err := db.First(&gang, reportedUser.GangID).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.gangNotFound")})
				return
			}

			// Get gang leader's ban record
			var leaderBan models.UserBan
			err := db.Where("user_id = ?", gang.OwnerID).First(&leaderBan).Error
			if err != nil {
				if err == gorm.ErrRecordNotFound {
					// Create new ban record if it doesn't exist
					leaderBan = models.UserBan{
						UserID: uint(gang.OwnerID),
					}
					if err := db.Create(&leaderBan).Error; err != nil {
						c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
						return
					}
				} else {
					// Handle other database errors
					c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
					return
				}
			}

			// Ban the gang leader
			finalBanDuration += int(leaderBan.GangImageBanBonus)
			banUntil = time.Now().Add(time.Duration(finalBanDuration) * time.Hour)
			leaderBan.GangImageBanUntil = &banUntil
			banReason = helpers.GetLocalizedMessage(c, "support.banReason.gangImageBan")

			// Reset gang image
			gang.ImgURL = ""
			if err := db.Save(&gang).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
				return
			}

			// Save leader's ban record
			if err := db.Save(&leaderBan).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
				return
			}

			// Send notification to gang leader about the ban
			remainingHours := math.Ceil(banUntil.Sub(time.Now()).Hours())
			message := fmt.Sprintf(helpers.GetLocalizedMessage(c, "support.bannedFor"), remainingHours, banReason)
			if err := helpers.SendMessageToUser(db, uint(gang.OwnerID), banTitle, message); err != nil {
				fmt.Printf("Failed to send gang image ban notification to gang leader %d: %v\n", gang.OwnerID, err)
			}
		}

		// Save user changes
		if err := db.Save(&reportedUser).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}

		// Save ban record
		if err := db.Save(&userBan).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
	}

	// Save report status
	if err := db.Save(&report).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "support.statusChanged")})
}
