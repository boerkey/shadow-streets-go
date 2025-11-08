package controllers

import (
	"fmt"
	"net/http"
	"shadow-streets/assets" // Corrected import path for assets package
	"shadow-streets/helpers"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	// "path/to/your/localization/package" // TODO: Import your actual localization package
)

// FaqQuestionItem holds the core question, answer, and highlights.
// Topic and Language are handled by the parent structures.
type FaqQuestionItem struct {
	Question       string   `json:"question"`
	Answer         string   `json:"answer"`
	HighlightWords []string `json:"highlightWords,omitempty"`
}

// FaqTopicGroupLang groups questions under a hardcoded topic name for a specific language.
type FaqTopicGroupLang struct {
	Topic     string            `json:"topic"` // Hardcoded (English) topic name
	Questions []FaqQuestionItem `json:"questions"`
}

// FaqResponseLang holds the final structured FAQ data, grouped by language.
type FaqResponseLang struct {
	FAQsByLanguage map[string][]FaqTopicGroupLang `json:"faqs_by_language"`
}

// --- FAQ Structure Definition ---
var faqStructure = map[uint8]int{
	1: 8, 2: 7, 3: 3, 4: 4, 5: 5, 6: 3, 7: 3,
}

// --- Topic ID to Hardcoded Name Mapping ---
// Using final English text directly as requested.
var topicIDToName = map[uint8]string{
	1: "General",
	2: "Gameplay",
	3: "Account & Billing",
	4: "Items",
	5: "Properties",
	6: "Gangs",
	7: "Combat & Interaction",
}

// GetFaq returns the list of FAQs grouped by language, then by hardcoded topic name.
func GetFaq(c *gin.Context) {
	finalResponseMap := make(map[string][]FaqTopicGroupLang)

	supportedLangs := make([]string, 0, len(assets.Languages))
	for lang := range assets.Languages {
		supportedLangs = append(supportedLangs, lang)
	}
	sort.Strings(supportedLangs)

	topicIDs := make([]int, 0, len(faqStructure))
	for tid := range faqStructure {
		topicIDs = append(topicIDs, int(tid))
	}
	sort.Ints(topicIDs)

	// Removed pre-calculation of localized names

	for _, lang := range supportedLangs {
		var langTopicGroups []FaqTopicGroupLang // Collect topic groups for this language

		// Get keywords for the current language (still needed for answer highlighting)
		keywordString := helpers.GetLocalizedMessageFromUser(lang, "common_keywords")
		langKeywordsRaw := strings.Split(keywordString, ",")
		langKeywords := make([]string, 0, len(langKeywordsRaw))
		for _, k := range langKeywordsRaw {
			trimmed := strings.TrimSpace(k)
			if trimmed != "" {
				langKeywords = append(langKeywords, trimmed)
			}
		}

		for _, topicIDInt := range topicIDs {
			topicID := uint8(topicIDInt)
			numItems, structureExists := faqStructure[topicID]
			topicName, nameExists := topicIDToName[topicID] // Get HARDCODED name directly

			if !structureExists || !nameExists {
				continue // Skip if structure or name is missing
			}

			var currentTopicQuestions []FaqQuestionItem // Questions for *this* topic/lang

			for i := 1; i <= numItems; i++ {
				qKey := fmt.Sprintf("faq_%d_question_%d", topicID, i)
				aKey := fmt.Sprintf("faq_%d_answer_%d", topicID, i)

				// Still get localized Question and Answer
				question := helpers.GetLocalizedMessageFromUser(lang, qKey)
				answer := helpers.GetLocalizedMessageFromUser(lang, aKey)

				if !strings.HasPrefix(question, "LANG MESSAGE NOT FOUND") && !strings.HasPrefix(answer, "LANG MESSAGE NOT FOUND") {
					highlightWords := []string{}
					seenHighlights := make(map[string]bool)
					answerLower := strings.ToLower(answer)

					for _, keyword := range langKeywords {
						if strings.Contains(answerLower, strings.ToLower(keyword)) {
							if !seenHighlights[keyword] {
								highlightWords = append(highlightWords, keyword)
								seenHighlights[keyword] = true
							}
						}
					}

					qItem := FaqQuestionItem{
						Question:       question,
						Answer:         answer,
						HighlightWords: highlightWords,
					}
					currentTopicQuestions = append(currentTopicQuestions, qItem)
				}
	}

			// If questions were found, create the topic group using the hardcoded name
			if len(currentTopicQuestions) > 0 {
				topicGroup := FaqTopicGroupLang{
					Topic:     topicName, // Use the hardcoded English name
					Questions: currentTopicQuestions,
				}
				langTopicGroups = append(langTopicGroups, topicGroup)
			}
		}

		// Add the collected topic groups for this language to the final map
		if len(langTopicGroups) > 0 {
			finalResponseMap[lang] = langTopicGroups
		}
	}

	response := FaqResponseLang{
		FAQsByLanguage: finalResponseMap,
	}
	c.JSON(http.StatusOK, response)
}
