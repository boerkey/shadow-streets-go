package constants

import "os"

// GetOneSignalAppID retrieves the OneSignal App ID from environment variables.
// Falls back to empty string if not set.
func GetOneSignalAppID() string {
	return os.Getenv("ONESIGNAL_APP_ID")
}

// GetOneSignalAPIKey retrieves the OneSignal API Key from environment variables.
// Falls back to empty string if not set.
func GetOneSignalAPIKey() string {
	return os.Getenv("ONESIGNAL_API_KEY")
} 