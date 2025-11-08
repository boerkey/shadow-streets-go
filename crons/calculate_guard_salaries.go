package crons

import (
	"log"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"

	"gorm.io/gorm"
)

func CalculateGuardSalaries(db *gorm.DB) {
	log.Printf("[INFO] CalculateGuardSalaries: Starting guard salary calculation process")
	
	// Fetch all guards with their upgrades (all types)
	var guards []models.UserGuard
	if err := db.Preload("Upgrades").Find(&guards).Error; err != nil {
		log.Printf("[ERROR] CalculateGuardSalaries: Failed to fetch guards: %v", err)
		return
	}

	log.Printf("[INFO] CalculateGuardSalaries: Found %d guards to process", len(guards))

	// Process each guard using index to modify the original
	for i := range guards {
		// Start a transaction for atomic updates
		tx := db.Begin()
		if tx.Error != nil {
			log.Printf("[ERROR] CalculateGuardSalaries: Failed to start transaction for guard %d: %v", guards[i].ID, tx.Error)
			continue
		}

		// Get fresh guard data within transaction
		var currentGuard models.UserGuard
		if err := tx.Preload("Upgrades").Where("id = ?", guards[i].ID).First(&currentGuard).Error; err != nil {
			log.Printf("[ERROR] CalculateGuardSalaries: Failed to get fresh guard data %d: %v", guards[i].ID, err)
			tx.Rollback()
			continue
		}
		
		log.Printf("[DEBUG] CalculateGuardSalaries: GuardID: %d - INITIAL STATE: Salary=%.2f, Status=%d", currentGuard.ID, currentGuard.Salary, currentGuard.Status)
		
		// Calculate total salary for this guard
		totalSalary := helpers.CalculateGuardSalary(&currentGuard)
		
		log.Printf("[DEBUG] CalculateGuardSalaries: GuardID: %d - Calculated salary: %.2f", currentGuard.ID, totalSalary)
		
		// Get the user that owns this guard
		var user models.User
		if err := tx.First(&user, currentGuard.UserID).Error; err != nil {
			log.Printf("[ERROR] CalculateGuardSalaries: Failed to get user %d for guard %d: %v", currentGuard.UserID, currentGuard.ID, err)
			tx.Rollback()
			continue
		}
		
		log.Printf("[DEBUG] CalculateGuardSalaries: GuardID: %d - User %d has %.2f money, needs %.2f", currentGuard.ID, user.ID, user.Money, totalSalary)
		
		// Check if user has enough money to pay the salary
		if user.Money >= totalSalary {
			// User can afford the salary - deduct money
			log.Printf("[DEBUG] CalculateGuardSalaries: GuardID: %d - User can afford salary, deducting money", currentGuard.ID)
			if err := helpers.SubtractMoneyFromUser(&user, totalSalary, tx); err != nil {
				log.Printf("[ERROR] CalculateGuardSalaries: Failed to subtract salary from user %d: %v", user.ID, err)
				// Set guard status to unpaid if we can't deduct money
				if err := tx.Model(&currentGuard).Updates(map[string]interface{}{
					"status": constants.USER_STATUS_SALARY_NOT_PAID,
					"salary": totalSalary,
				}).Error; err != nil {
					log.Printf("[ERROR] CalculateGuardSalaries: Failed to save guard %d status: %v", currentGuard.ID, err)
				}
				tx.Rollback()
				continue
			}
			
			// Reset status to FREE if it was previously unpaid
			if currentGuard.Status == constants.USER_STATUS_SALARY_NOT_PAID {
				currentGuard.Status = constants.USER_STATUS_FREE
			}
			
			// Save both user and guard changes
			if err := tx.Save(&user).Error; err != nil {
				log.Printf("[ERROR] CalculateGuardSalaries: Failed to save user %d: %v", user.ID, err)
				tx.Rollback()
				continue
			}
			
			if err := tx.Model(&currentGuard).Updates(map[string]interface{}{
				"status": currentGuard.Status,
				"salary": totalSalary,
			}).Error; err != nil {
				log.Printf("[ERROR] CalculateGuardSalaries: Failed to save guard %d: %v", currentGuard.ID, err)
				tx.Rollback()
				continue
			}
			
			if err := tx.Commit().Error; err != nil {
				log.Printf("[ERROR] CalculateGuardSalaries: Failed to commit transaction for guard %d: %v", currentGuard.ID, err)
				tx.Rollback()
				continue
			}
			
			log.Printf("[INFO] CalculateGuardSalaries: GuardID: %d - Salary %.2f paid successfully", currentGuard.ID, totalSalary)
		} else {
			// User cannot afford the salary
			log.Printf("[WARN] CalculateGuardSalaries: User %d cannot afford guard %d salary (Has: %.2f, Needs: %.2f)", 
				user.ID, currentGuard.ID, user.Money, totalSalary)
			
			// Set guard status to unpaid and update salary
			currentGuard.Status = constants.USER_STATUS_SALARY_NOT_PAID
			currentGuard.Salary = totalSalary
			
			if err := tx.Save(&currentGuard).Error; err != nil {
				log.Printf("[ERROR] CalculateGuardSalaries: Failed to save guard %d status: %v", currentGuard.ID, err)
				tx.Rollback()
				continue
			}
			
			if err := tx.Commit().Error; err != nil {
				log.Printf("[ERROR] CalculateGuardSalaries: Failed to commit transaction for guard %d: %v", currentGuard.ID, err)
				tx.Rollback()
				continue
			}
			
			log.Printf("[INFO] CalculateGuardSalaries: GuardID: %d - Status set to SALARY_NOT_PAID", currentGuard.ID)
		}
		
		// Verify the changes were saved
		var verifyGuard models.UserGuard
		if err := db.First(&verifyGuard, currentGuard.ID).Error; err != nil {
			log.Printf("[ERROR] CalculateGuardSalaries: Failed to verify guard %d: %v", currentGuard.ID, err)
		} else {
			log.Printf("[DEBUG] CalculateGuardSalaries: GuardID: %d - Final state: Salary=%.2f, Status=%d", 
				verifyGuard.ID, verifyGuard.Salary, verifyGuard.Status)
		}

		log.Printf("[INFO] CalculateGuardSalaries: Processing guard %d/%d (ID: %d, UserID: %d)", 
			i+1, len(guards), currentGuard.ID, currentGuard.UserID)

		// Calculate new salary
		newSalary := helpers.CalculateGuardSalary(&currentGuard)

		// Check if salary needs updating
		if currentGuard.Salary != newSalary {
			// Update salary
			currentGuard.Salary = newSalary
			if err := tx.Save(&currentGuard).Error; err != nil {
				log.Printf("[ERROR] CalculateGuardSalaries: Failed to update guard %d salary: %v", currentGuard.ID, err)
				tx.Rollback()
				continue
			}
			if err := tx.Commit().Error; err != nil {
				log.Printf("[ERROR] CalculateGuardSalaries: Failed to commit transaction for guard %d: %v", currentGuard.ID, err)
				tx.Rollback()
				continue
			}
			log.Printf("[INFO] CalculateGuardSalaries: GuardID: %d - Salary updated to %.2f", currentGuard.ID, newSalary)
		}
	}

	log.Printf("[INFO] CalculateGuardSalaries: Guard salary calculation process completed")
}