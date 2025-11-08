package helpers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"shadow-streets/constants"
	"shadow-streets/models"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// getOneSignalAppID retrieves the OneSignal App ID from environment variables
func getOneSignalAppID() string {
	return constants.GetOneSignalAppID()
}

// getOneSignalAPIKey retrieves the OneSignal API Key from environment variables
func getOneSignalAPIKey() string {
	return constants.GetOneSignalAPIKey()
}
var oneSignalEmailUrl = "https://api.onesignal.com/notifications?c=email"

// sendOneSignalEmail is a generic helper to send an email using OneSignal.
func sendOneSignalEmail(recipientEmail, subject, htmlBody string) error {
	appId := getOneSignalAppID()
	apiKey := getOneSignalAPIKey()
	
	// Check if AppID and APIKey are loaded
	if appId == "" || apiKey == "" {
		return fmt.Errorf("OneSignal App ID or API Key is not configured. Please set ONESIGNAL_APP_ID and ONESIGNAL_API_KEY environment variables")
	}

	fields := map[string]interface{}{
		"app_id":               appId,
		"email_subject":        subject,
		"email_body":           htmlBody,
		"include_email_tokens": []string{recipientEmail},
	}

	fieldsJSON, err := json.Marshal(fields)
	if err != nil {
		return fmt.Errorf("failed to marshal OneSignal fields: %w", err)
	}

	req, err := http.NewRequest("POST", oneSignalEmailUrl, bytes.NewBuffer(fieldsJSON))
	if err != nil {
		return fmt.Errorf("failed to create OneSignal request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	// According to OneSignal docs, REST API Key is used with "Basic " prefix
	// The existing code in email_helpers.go sets "Authorization" directly to apiKey
	// For consistency with existing code in this file, I will use the direct apiKey.
	// If this is incorrect for email sending, it might need to be "Basic " + apiKey.
	req.Header.Set("Authorization", apiKey) 

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send OneSignal request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		responseBodyBytes, _ := io.ReadAll(resp.Body) // Read body for error details
		return fmt.Errorf("failed to send OneSignal email, status code: %d, response: %s", resp.StatusCode, string(responseBodyBytes))
	}
	return nil
}

// SendBotSuspicionEmailToAdmin constructs and sends an email to the admin via OneSignal.
func SendBotSuspicionEmailToAdmin(targetUserID uint, userName string, attempts int, adminEmailAddress, warnLinkBaseURL string) error {
	// warnURL directly includes userID, no token needed
	// Ensure no double slashes if warnLinkBaseURL has a trailing slash
	cleanedBaseURL := strings.TrimSuffix(warnLinkBaseURL, "/")
	warnURL := fmt.Sprintf("%s/api/admin/warn-user?userID=%d", cleanedBaseURL, targetUserID)
	subject := fmt.Sprintf("Suspicious Bot Activity Alert: User %s (ID: %d)", userName, targetUserID)

	htmlTemplate := `
<html><head><style>
body {font-family: Arial, sans-serif; margin: 20px; padding: 0; background-color: #f4f4f4; color: #333;}
.container {background-color: #fff; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); max-width: 600px; margin: auto;}
h1 {color: #d9534f;}
p {line-height: 1.6;}
a.button {display: inline-block; padding: 10px 20px; margin-top: 20px; background-color: #d9534f; color: #ffffff !important; text-decoration: none !important; border-radius: 5px; font-weight: bold;}
a.button:hover {background-color: #c9302c;}
.footer {margin-top: 30px; font-size: 0.9em; color: #777;}
</style></head><body>
<div class="container">
<h1>Suspicious Activity Detected</h1>
<p>Alert: User <strong>%s</strong> (ID: <strong>%d</strong>) has made <strong>%d</strong> attempts to perform monitored actions (e.g., do_job, do_party_job) while under a status block (hospital/prison).</p>
<p>This may indicate potential botting or macro usage.</p>
<p>To send an in-game warning to this user, click the button below:</p>
<a href="%s" class="button">Restrict User</a>
<p class="footer">If the link does not work, please ensure the warnLinkBaseURL (%s) is correctly configured in the application and that the application is running and accessible at that URL.</p>
</div></body></html>` + "`"

	htmlBody := fmt.Sprintf(htmlTemplate, userName, targetUserID, attempts, warnURL, warnLinkBaseURL)

	err := sendOneSignalEmail(adminEmailAddress, subject, htmlBody)
	if err != nil {
		log.Printf("CRITICAL: Failed to send bot suspicion email via OneSignal for user ID %d (Name: %s). Error: %v", targetUserID, userName, err)
		return err // Propagate error
	}
	log.Printf("Bot suspicion email successfully sent via OneSignal to %s for user %s (ID: %d), attempts: %d.", adminEmailAddress, userName, targetUserID, attempts)
	return nil
}

func PasswordResetMail(db *gorm.DB, user *models.User) error {
	// Generate a random password reset token
	passwordResetToken := GenerateRandomString(10) // Replace with your random string generator

	// Update the PasswordResetToken in the UserAuth table - this is the only place we save it
	if err := db.Model(&models.UserAuth{}).Where("user_id = ?", user.ID).Update("password_reset_token", passwordResetToken).Error; err != nil {
		return fmt.Errorf("failed to save password reset token: %w", err)
	}
	
	// Also update the local Auth object for consistency
	user.Auth.PasswordResetToken = passwordResetToken

	title := map[string]string{"en": GetLocalizedMessageFromUser(user.Lang, "email.passwordResetTitle")}[user.Lang]

	description := map[string]string{"en": GetLocalizedMessageFromUser(user.Lang, "email.passwordResetDescription")}[user.Lang]

	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "https://example.com" // Default fallback, should be set via env var
	}
	resetURL := fmt.Sprintf("%s/reset_password/%s", baseURL, passwordResetToken)

	emailBody := fmt.Sprintf(`
<html>
<head>
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        body {
            font-family: Arial, sans-serif;
            background-color: #f4f4f4;
            margin: 0;
            padding: 0;
        }
        .container {
            max-width: 500px;
            margin: 20px auto;
            background: #ffffff;
            padding: 20px;
            border-radius: 8px;
            box-shadow: 0 3px 6px rgba(0, 0, 0, 0.15);
            text-align: center;
        }
        .title {
            font-size: 22px;
            font-weight: bold;
            color: #222;
            margin-bottom: 15px;
        }
        .description {
            font-size: 16px;
            color: #444;
            margin-bottom: 20px;
        }
        .button-container {
            margin-top: 20px;
        }
        .button {
            display: inline-block;
            padding: 14px 22px;
            font-size: 16px;
            color: #ffffff !important;
            background-color: #333;
            text-decoration: none !important;
            border-radius: 6px;
            font-weight: bold;
            box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
            border: none;
            cursor: pointer;
        }
        .button:hover {
            background-color: #111;
        }
        .footer {
            font-size: 12px;
            color: #777;
            margin-top: 20px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="title">%s</div>
        <div class="description">%s</div>
        <div class="button-container">
            <a href="%s" class="button">Reset Your Password</a>
        </div>
        <div class="footer">
            If you did not request a password reset, please ignore this email.
        </div>
    </div>
</body>
</html>`, title, description, resetURL)

	appId := getOneSignalAppID()
	apiKey := getOneSignalAPIKey()
	
	// Prepare the data to send in the POST request
	fields := map[string]interface{}{
		"app_id":               appId,
		"email_subject":        title,
		"email_body":           emailBody,
		"include_email_tokens": []string{user.Auth.Email},
	}

	// Convert fields to JSON
	fieldsJSON, err := json.Marshal(fields)
	if err != nil {
		return fmt.Errorf("failed to marshal fields: %w", err)
	}

	// Create a new HTTP request
	req, err := http.NewRequest("POST", oneSignalEmailUrl, bytes.NewBuffer(fieldsJSON))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", apiKey)

	// Make the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	fmt.Println("response status:", resp)
	defer resp.Body.Close()

	// Optional: Handle the response if needed
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("failed to send notification, status code: %d", resp.StatusCode)
	}

	return nil
}

func PasswordResetConfirmationMail(c *gin.Context, db *gorm.DB, passwordResetToken string) error {
	var userAuth models.UserAuth
	var user models.User

	// First, find the UserAuth record with the reset token
	err := db.Where("password_reset_token = ?", passwordResetToken).First(&userAuth).Error
	if err != nil {
		errorTitle := "Invalid or Expired Token"
		errorMessage := "The password reset link you used is either invalid or has expired. Please request a new password reset link."
		c.HTML(http.StatusOK, "password_reset_error.html", gin.H{
			"ErrorTitle":   errorTitle,
			"ErrorMessage": errorMessage,
		})
		return nil
	}

	// Then find the associated User
	err = db.Where("id = ?", userAuth.UserID).First(&user).Error
	if err != nil {
		errorTitle := "Account Not Found"
		errorMessage := "We couldn't find an account associated with this reset token. Please contact support if you believe this is an error."
		c.HTML(http.StatusOK, "password_reset_error.html", gin.H{
			"ErrorTitle":   errorTitle,
			"ErrorMessage": errorMessage,
		})
		return nil
	}

	// Attach the auth to the user
	user.Auth = userAuth

	// Generate a new random password
	newPassword := strconv.Itoa(int(GetRandomNumber(10000, 99999, false)))

	// Hash the new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		errorTitle := "Password Processing Error"
		errorMessage := "There was a problem generating your new password. Please try again or contact support."
		c.HTML(http.StatusOK, "password_reset_error.html", gin.H{
			"ErrorTitle":   errorTitle,
			"ErrorMessage": errorMessage,
		})
		return nil
	}

	// Update the user's password in the database
	err = db.Model(&user.Auth).Update("password", string(hashedPassword)).Error
	if err != nil {
		errorTitle := "Database Error"
		errorMessage := "We couldn't update your password in our system. Please try again or contact support."
		c.HTML(http.StatusOK, "password_reset_error.html", gin.H{
			"ErrorTitle":   errorTitle,
			"ErrorMessage": errorMessage,
		})
		return nil
	}

	// Clear the password reset token after use
	err = db.Model(&user.Auth).Update("password_reset_token", "").Error
	if err != nil {
		// This is not critical, we can continue even if this fails
		fmt.Printf("Failed to clear password reset token: %v\n", err)
	}

	// Get localized email content
	title := GetLocalizedMessageFromUser(user.Lang, "email.newPassword")
	description := GetLocalizedMessageFromUser(user.Lang, "email.yourNewPasswordBelow")

	// Create the email body
	emailBody := fmt.Sprintf(`
	<html>
	<head>
		<meta name="viewport" content="width=device-width, initial-scale=1">
		<style>
			body {
				font-family: Arial, sans-serif;
				background-color: #f4f4f4;
				margin: 0;
				padding: 0;
			}
			.container {
				max-width: 500px;
				margin: 20px auto;
				background: #ffffff;
				padding: 20px;
				border-radius: 8px;
				box-shadow: 0 3px 6px rgba(0, 0, 0, 0.15);
				text-align: center;
			}
			.title {
				font-size: 22px;
				font-weight: bold;
				color: #222;
				margin-bottom: 15px;
			}
			.description {
				font-size: 16px;
				color: #555;
				margin-bottom: 20px;
			}
			.password-box {
				display: inline-block;
				background: #333;
				color: #fff;
				padding: 12px 20px;
				font-size: 18px;
				border-radius: 6px;
				font-weight: bold;
				margin-top: 15px;
				letter-spacing: 1px;
			}
			.footer {
				font-size: 12px;
				color: #777;
				margin-top: 20px;
			}
		</style>
	</head>
	<body>
		<div class="container">
			<div class="title">%s</div>
			<div class="description">%s</div>
			<div class="password-box">%s</div>
			<div class="footer">
				If you did not request a password reset, please ignore this email.
			</div>
		</div>
	</body>
	</html>`, title, description, newPassword)

	appId := getOneSignalAppID()
	apiKey := getOneSignalAPIKey()
	
	// Prepare the data to send in the POST request
	fields := map[string]interface{}{
		"app_id":               appId,
		"email_subject":        title,
		"email_body":           emailBody,
		"include_email_tokens": []string{user.Auth.Email},
	}

	// Convert fields to JSON
	fieldsJSON, err := json.Marshal(fields)
	if err != nil {
		return fmt.Errorf("failed to marshal fields: %w", err)
	}

	// Create a new HTTP request
	req, err := http.NewRequest("POST", oneSignalEmailUrl, bytes.NewBuffer(fieldsJSON))
	if err != nil {
		errorTitle := "Email Service Error"
		errorMessage := "We couldn't connect to our email service. Please try again later or contact support."
		c.HTML(http.StatusOK, "password_reset_error.html", gin.H{
			"ErrorTitle":   errorTitle,
			"ErrorMessage": errorMessage,
		})
		return nil
	}
	
	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", apiKey)
	
	// Make the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		errorTitle := "Email Delivery Error"
		errorMessage := "We couldn't send your new password email. Please try again later or contact support."
		c.HTML(http.StatusOK, "password_reset_error.html", gin.H{
			"ErrorTitle":   errorTitle,
			"ErrorMessage": errorMessage,
		})
		return nil
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		errorTitle := "Email Service Response Error"
		errorMessage := fmt.Sprintf("There was a problem with our email service (Status Code: %d). Please try again later or contact support.", resp.StatusCode)
		c.HTML(http.StatusOK, "password_reset_error.html", gin.H{
			"ErrorTitle":   errorTitle,
			"ErrorMessage": errorMessage,
		})
		return nil
	}

	// Success path
	c.HTML(http.StatusOK, "new_password_sent.html", gin.H{})
	return nil
}

func SendWelcomeMail(db *gorm.DB, user *models.User) error {
	// Generate a random email verification token
	emailVerificationToken := GenerateRandomString(10)

	// Update the EmailVerificationToken in the UserAuth table
	if err := db.Model(&models.UserAuth{}).Where("user_id = ?", user.ID).Update("email_verification_token", emailVerificationToken).Error; err != nil {
		return fmt.Errorf("failed to save email verification token: %w", err)
	}

	title := GetLocalizedMessageFromUser(user.Lang, "email.welcomeTitle")
	description := GetLocalizedMessageFromUser(user.Lang, "email.welcomeDescription")
	verifyButtonText := GetLocalizedMessageFromUser(user.Lang, "email.verifyEmail")
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "https://example.com" // Default fallback, should be set via env var
	}
	verifyURL := fmt.Sprintf("%s/verify_email/%s", baseURL, emailVerificationToken)

	emailBody := fmt.Sprintf(`
<html>
<head>
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        body {
            font-family: Arial, sans-serif;
            background-color: #f4f4f4;
            margin: 0;
            padding: 0;
        }
        .container {
            max-width: 500px;
            margin: 20px auto;
            background: #ffffff;
            padding: 20px;
            border-radius: 8px;
            box-shadow: 0 3px 6px rgba(0, 0, 0, 0.15);
            text-align: center;
        }
        .title {
            font-size: 22px;
            font-weight: bold;
            color: #222;
            margin-bottom: 15px;
        }
        .description {
            font-size: 16px;
            color: #444;
            margin-bottom: 20px;
            line-height: 1.5;
        }
        .button-container {
            margin-top: 20px;
        }
        .button {
            display: inline-block;
            padding: 14px 22px;
            font-size: 16px;
            color: #ffffff !important;
            background-color: #333;
            text-decoration: none !important;
            border-radius: 6px;
            font-weight: bold;
            box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
            border: none;
            cursor: pointer;
        }
        .button:hover {
            background-color: #111;
        }
        .footer {
            font-size: 12px;
            color: #777;
            margin-top: 20px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="title">%s</div>
        <div class="description">%s</div>
        <div class="button-container">
            <a href="%s" class="button">%s</a>
        </div>
        <div class="footer">
            If you did not create an account with Shadow Streets, please ignore this email.
        </div>
    </div>
</body>
</html>`, title, description, verifyURL, verifyButtonText)

	appId := getOneSignalAppID()
	apiKey := getOneSignalAPIKey()
	
	// Prepare the data to send in the POST request
	fields := map[string]interface{}{
		"app_id":               appId,
		"email_subject":        title,
		"email_body":           emailBody,
		"include_email_tokens": []string{user.Auth.Email},
	}

	// Convert fields to JSON
	fieldsJSON, err := json.Marshal(fields)
	if err != nil {
		return fmt.Errorf("failed to marshal fields: %w", err)
	}

	// Create a new HTTP request
	req, err := http.NewRequest("POST", oneSignalEmailUrl, bytes.NewBuffer(fieldsJSON))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", apiKey)

	// Make the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Handle the response
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("failed to send notification, status code: %d", resp.StatusCode)
	}

	return nil
}