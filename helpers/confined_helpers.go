package helpers

import (
	"errors"
	"fmt"
	"log"
	"math/rand"
	"shadow-streets/constants"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

// PutUserToPrison attempts to set the user's status to JAILED.
// It first checks for a 30-minute cooldown since the last prison time.
// If cooldown is active, user status is not changed, and a cooldown message is returned.
// Otherwise, it checks for prison escape chance bonus and updates the user object in memory (status, block time) and updates UserTimeout.LastPrisonAt.
// The caller is responsible for saving the main user object if changes are made.
func PutUserToPrison(db *gorm.DB, user *models.User, duration int, lang string) (string, error) {
	if user == nil {
		return "", errors.New("invalid user provided to PutUserToPrison")
	}

	now := time.Now()
	var userTimeout models.UserTimeout
	// Fetch UserTimeout first to check cooldown and then to update
	if err := db.Where("user_id = ?", user.ID).FirstOrCreate(&userTimeout, models.UserTimeout{UserID: user.ID}).Error; err != nil {
		log.Printf("Error fetching/creating UserTimeout for UserID %d in PutUserToPrison: %v", user.ID, err)
		// Proceed without cooldown check if UserTimeout fetch fails, but log it.
		// The LastPrisonAt update might also fail later or might create the record then.
	} else {
		if userTimeout.LastPrisonAt != nil {
			cooldownEndTime := userTimeout.LastPrisonAt.Add(constants.CONFINED_COOLDOWN_DURATION)
			if now.Before(cooldownEndTime) {
				remainingTime := time.Until(cooldownEndTime).Round(time.Second)
				log.Printf("User %s (ID: %d) PutUserToPrison cooldown active. Remaining: %s", user.Name, user.ID, remainingTime)
				formatString := GetLocalizedMessageFromUser(lang, "errors.cantDoActionWait")
				return fmt.Sprintf(formatString, FormatDuration(int(remainingTime.Seconds()), lang)), nil
			}
		}
	}

	// Check for prison escape chance bonus
	prisonEscapeChance := GetBonusValue(db, user, constants.USER_BONUS_TYPE_PRISON_AVOID_CHANCE)
	if prisonEscapeChance > 0 {
		escapeRoll := rand.Float64()
		log.Printf("User %s (ID: %d) prison escape chance: %.2f%%, roll: %.2f", user.Name, user.ID, prisonEscapeChance*100, escapeRoll)
		
		if escapeRoll < prisonEscapeChance {
			log.Printf("User %s (ID: %d) escaped prison due to escape chance bonus!", user.Name, user.ID)
			escapedMessage := GetLocalizedMessageFromUser(lang, "prison.escaped")
			if escapedMessage == "prison.escaped" {
				escapedMessage = "You managed to escape before being imprisoned!"
			}
			return escapedMessage, nil
		}
	}

	// Cooldown passed or no previous prison time, proceed to set to prison
	releaseTime := now.Add(time.Duration(duration) * time.Second)
	user.Status = constants.USER_STATUS_JAIL
	user.StatusBlockUntil = &releaseTime

	// Update UserTimeout.LastPrisonAt
	userTimeout.LastPrisonAt = &now // userTimeout is already fetched or initialized
	if err := db.Save(&userTimeout).Error; err != nil {
		log.Printf("Error saving UserTimeout for UserID %d after setting LastPrisonAt: %v", user.ID, err)
		// Log and continue, primary function is to update user status in memory.
	}

	durationFormatted := FormatDuration(duration, lang)
	localizedFormatString := GetLocalizedMessageFromUser(lang, "youAreJailedFor")
	finalMessage := fmt.Sprintf(localizedFormatString, durationFormatted)
	AddToUserStatistic(db, user.ID, constants.STATISTIC_PRISON)

	log.Printf("User %s (ID: %d) status updated to JAILED in memory for %d seconds.", user.Name, user.ID, duration)
	return finalMessage, nil
}

// HospitalizeUser attempts to set the user's status to HOSPITALIZED.
// It first checks for a 30-minute cooldown since the last hospital time.
// If cooldown is active, user status is not changed, and a cooldown message is returned.
// Otherwise, it checks for hospital escape chance bonus and updates user status, saves the user, and updates UserTimeout.LastHospitalAt.
func HospitalizeUser(db *gorm.DB, user *models.User, duration int) (bool, string, error) {
	if user == nil {
		return false, "", errors.New("invalid user provided to HospitalizeUser")
	}

	now := time.Now()
	var userTimeout models.UserTimeout

	// Fetch UserTimeout first to check cooldown
	if err := db.Where("user_id = ?", user.ID).FirstOrCreate(&userTimeout, models.UserTimeout{UserID: user.ID}).Error; err != nil {
		log.Printf("Error fetching/creating UserTimeout for UserID %d in HospitalizeUser: %v", user.ID, err)
		// Proceed without cooldown check if UserTimeout fetch fails, but log it.
		// The LastHospitalAt update might also fail later or might create the record then.
	} else {
		if userTimeout.LastHospitalAt != nil {
			cooldownEndTime := userTimeout.LastHospitalAt.Add(constants.CONFINED_COOLDOWN_DURATION)
			if now.Before(cooldownEndTime) {
				remainingTime := time.Until(cooldownEndTime).Round(time.Second)
				log.Printf("User %s (ID: %d) HospitalizeUser cooldown active. Remaining: %s", user.Name, user.ID, remainingTime)
				formatString := GetLocalizedMessageFromUser(user.Lang, "errors.cantDoActionWait")
				return false, fmt.Sprintf(formatString, FormatDuration(int(remainingTime.Seconds()), user.Lang)), nil
			}
		}
	}

	// Check for hospital escape chance bonus
	hospitalEscapeChance := GetBonusValue(db, user, constants.USER_BONUS_TYPE_HOSPITAL_AVOID_CHANCE)
	if hospitalEscapeChance > 0 {
		escapeRoll := rand.Float64()
		log.Printf("User %s (ID: %d) hospital escape chance: %.2f%%, roll: %.2f", user.Name, user.ID, hospitalEscapeChance*100, escapeRoll)
		
		if escapeRoll < hospitalEscapeChance {
			log.Printf("User %s (ID: %d) escaped hospitalization due to escape chance bonus!", user.Name, user.ID)
			escapedMessage := GetLocalizedMessageFromUser(user.Lang, "hospital.escaped")
			if escapedMessage == "hospital.escaped" {
				escapedMessage = "You managed to avoid hospitalization!"
			}
			return false, escapedMessage, nil
		}
	}

	// Cooldown passed or no previous hospital time, proceed to hospitalize
	releaseTime := now.Add(time.Duration(duration) * time.Second)
	user.Status = constants.USER_STATUS_HOSPITALIZED
	user.StatusBlockUntil = &releaseTime

	if err := db.Save(&user).Error; err != nil {
		log.Printf("Error updating user ID %d for hospitalization: %v", user.ID, err)
		return false, "", err
	}

	// Update UserTimeout.LastHospitalAt
	userTimeout.LastHospitalAt = &now // userTimeout is already fetched or initialized
	if err := db.Save(&userTimeout).Error; err != nil {
		log.Printf("Error saving UserTimeout for UserID %d after setting LastHospitalAt: %v", user.ID, err)
		// Log and continue as the primary user update was successful.
	}
	
	durationFormatted := FormatDuration(duration, user.Lang)
	successMessage := fmt.Sprintf(GetLocalizedMessageFromUser(user.Lang, "hospital.notification.message"), durationFormatted) // Assuming this key exists
	// Fallback or more generic message if the specific key is not found or suitable
	if successMessage == "hospital.notification.message" { // crude check if GetLocalizedMessageFromUser returns key
		successMessage = fmt.Sprintf("User %s has been hospitalized for %s", user.Name, durationFormatted)
	}
	AddToUserStatistic(db, user.ID, constants.STATISTIC_HOSPITAL)

	log.Printf("User %s (ID: %d) has been hospitalized for %s.", user.Name, user.ID, durationFormatted)
	return true, successMessage, nil
}

func CheckIsUserConfined(db *gorm.DB, userID uint) (bool, error) {
	user, err := GetUserByID(userID, db)
	if err != nil {
		return false, err
	}

	return user.Status == constants.USER_STATUS_JAIL || user.Status == constants.USER_STATUS_HOSPITALIZED, nil
}

// IsPrisonCooldownActive checks if the user is currently within the prison cooldown period.
// It returns true if the cooldown is active, false otherwise, along with any error encountered.
func IsPrisonCooldownActive(db *gorm.DB, userID uint) (bool, error) {
	now := time.Now()
	var userTimeout models.UserTimeout
	if err := db.Where("user_id = ?", userID).FirstOrCreate(&userTimeout, models.UserTimeout{UserID: userID}).Error; err != nil {
		// Log the error but allow proceeding as if no cooldown (or handle as critical error depending on desired behavior)
		log.Printf("[WARN] IsPrisonCooldownActive: Error fetching/creating UserTimeout for UserID %d: %v. Assuming cooldown not active.", userID, err)
		return false, err // Return error so caller can decide
	}

	if userTimeout.LastPrisonAt != nil {
		cooldownEndTime := userTimeout.LastPrisonAt.Add(constants.CONFINED_COOLDOWN_DURATION)
		if now.Before(cooldownEndTime) {
			return true, nil // Cooldown is active
		}
	}
	return false, nil // Cooldown is not active or LastPrisonAt is nil
}

// IsHospitalCooldownActive checks if the user is currently within the hospital cooldown period.
// It returns true if the cooldown is active, false otherwise, along with any error encountered.
func IsHospitalCooldownActive(db *gorm.DB, userID uint) (bool, error) {
	now := time.Now()
	var userTimeout models.UserTimeout
	if err := db.Where("user_id = ?", userID).FirstOrCreate(&userTimeout, models.UserTimeout{UserID: userID}).Error; err != nil {
		log.Printf("[WARN] IsHospitalCooldownActive: Error fetching/creating UserTimeout for UserID %d: %v. Assuming cooldown not active.", userID, err)
		return false, err
	}

	if userTimeout.LastHospitalAt != nil {
		cooldownEndTime := userTimeout.LastHospitalAt.Add(constants.CONFINED_COOLDOWN_DURATION)
		if now.Before(cooldownEndTime) {
			return true, nil // Cooldown is active
		}
	}
	return false, nil // Cooldown is not active or LastHospitalAt is nil
}

func PutGuardToPrison(db *gorm.DB, guard *models.UserGuard, duration int) error {
	if guard == nil {
		return errors.New("invalid guard provided to PutGuardToPrison")
	}

	now := time.Now()
	log.Printf("[DEBUG] PutGuardToPrison: GuardID: %d - Starting imprisonment process, duration: %d seconds", guard.ID, duration)
	log.Printf("[DEBUG] PutGuardToPrison: GuardID: %d - Current status: %d, LastActivity: %v", guard.ID, guard.Status, guard.LastActivity)
	
	// Set guard to prison
	releaseTime := now.Add(time.Duration(duration) * time.Second)
	guard.Status = constants.USER_STATUS_JAIL
	guard.StatusBlockUntil = &releaseTime
	
	log.Printf("[INFO] PutGuardToPrison: GuardID: %d - Setting status to JAIL (%d), release time: %v", 
		guard.ID, constants.USER_STATUS_JAIL, releaseTime)
	
	// Save guard state
	if err := db.Save(guard).Error; err != nil {
		log.Printf("[ERROR] PutGuardToPrison: Error saving guard %d to prison: %v", guard.ID, err)
		return err
	}

	log.Printf("[SUCCESS] PutGuardToPrison: Guard %d (UserID: %d) status updated to JAILED for %d seconds, release at: %v", 
		guard.ID, guard.UserID, duration, releaseTime)
	return nil
}

			