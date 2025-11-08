package helpers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"shadow-streets/constants"
)

type OneSignalNotification struct {
	AppID    string            `json:"app_id"`
	Contents map[string]string `json:"contents"`
	Headings map[string]string `json:"headings,omitempty"`
	Data     map[string]string `json:"data,omitempty"`
	IncludePlayerIDs []string  `json:"include_player_ids,omitempty"`
}

func SendOneSignalNotification(notification OneSignalNotification) error {
	// Ensure AppID is set
	if notification.AppID == "" {
		notification.AppID = constants.GetOneSignalAppID()
		if notification.AppID == "" {
			return fmt.Errorf("ONESIGNAL_APP_ID environment variable is not set")
		}
	}
	
	// Convert notification to JSON
	jsonData, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("error marshaling notification: %w", err)
	}

	// Create HTTP request with the correct URL
	req, err := http.NewRequest("POST", "https://api.onesignal.com/notifications?c=push", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}

	apiKey := constants.GetOneSignalAPIKey()
	if apiKey == "" {
		return fmt.Errorf("ONESIGNAL_API_KEY environment variable is not set")
	}
	authKey := "Key " + apiKey

	// Set headers with correct name and value
	req.Header.Set("accept", "application/json")
	req.Header.Set("Authorization", authKey)
	req.Header.Set("content-type", "application/json")

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response: %w", err)
	}

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("onesignal API error: %s", string(body))
	}

	return nil
} 