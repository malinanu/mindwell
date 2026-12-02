package notifications

import (
	"fmt"
	"strings"
)

// ProtectedPlaceholders are forbidden in any notification template per Hard Rule #2.
var ProtectedPlaceholders = []string{
	"{{body}}",
	"{{notes}}",
	"{{answers}}",
	"{{phone}}",
	"{{email}}",
	"{{risk_details}}",
	"{{practitioner_name}}",
	"{{specialty}}",
	"{{reason_for_care}}",
	"{{message}}",
}

// Template holds neutral notification copy for a specific template ID and locale.
type Template struct {
	ID      string
	Locale  string
	Subject string
	Body    string
}

var catalog = map[string]map[string]Template{
	"account_update": {
		"en": {
			ID:      "account_update",
			Locale:  "en",
			Subject: "You have a new update",
			Body:    "You have a new update on your MindWell account. Please sign in to view it.",
		},
		"si": {
			ID:      "account_update",
			Locale:  "si",
			Subject: "ඔබට නව යාවත්කාලීනයක් ඇත",
			Body:    "ඔබගේ MindWell ගිණුමේ නව යාවත්කාලීනයක් ඇත. එය බැලීමට කරුණාකර පිවිසෙන්න.",
		},
		"ta": {
			ID:      "account_update",
			Locale:  "ta",
			Subject: "உங்களுக்கு புதிய அறிவிப்பு உள்ளது",
			Body:    "உங்கள் MindWell கணக்கில் புதிய அறிவிப்பு உள்ளது. அதைப் பார்க்க உள்நுழையவும்.",
		},
	},
	"session_reminder": {
		"en": {
			ID:      "session_reminder",
			Locale:  "en",
			Subject: "You have an upcoming MindWell session",
			Body:    "You have an upcoming MindWell session. Please sign in to view the time and join.",
		},
		"si": {
			ID:      "session_reminder",
			Locale:  "si",
			Subject: "ඔබට ඉදිරි MindWell සැසියක් ඇත",
			Body:    "ඔබට ඉදිරි MindWell සැසියක් ඇත. වේලාව බැලීමට සහ සම්බන්ධ වීමට පිවිසෙන්න.",
		},
		"ta": {
			ID:      "session_reminder",
			Locale:  "ta",
			Subject: "உங்களுக்கு வரவிருக்கும் MindWell அமர்வு உள்ளது",
			Body:    "உங்களுக்கு வரவிருக்கும் MindWell அமர்வு உள்ளது. நேரத்தைப் பார்க்க உள்நுழையவும்.",
		},
	},
	"crisis_page": {
		"en": {
			ID:      "crisis_page",
			Locale:  "en",
			Subject: "Urgent responder action required",
			Body:    "An urgent safety flag requires your immediate review in the MindWell Crisis Console.",
		},
		"si": {
			ID:      "crisis_page",
			Locale:  "si",
			Subject: "හදිසි ප්\u200dරතිචාර දැක්වීම අවශ්\u200dයයි",
			Body:    "MindWell හදිසි කොන්සෝලයේ ක්ෂණික සමාලෝචනයක් අවශ්\u200dය වේ.",
		},
		"ta": {
			ID:      "crisis_page",
			Locale:  "ta",
			Subject: "அவசர பதில் நடவடிக்கை தேவை",
			Body:    "MindWell அவசர கட்டுப்பாட்டுப் பலகத்தில் உடனடி மதிப்பாய்வு தேவைப்படுகிறது.",
		},
	},
}

// RenderTemplate looks up a neutral template by ID and locale (falling back to English).
func RenderTemplate(templateID, locale string) (Template, error) {
	byLocale, ok := catalog[templateID]
	if !ok {
		return Template{}, fmt.Errorf("unknown notification template %q", templateID)
	}
	if t, ok := byLocale[locale]; ok {
		return t, nil
	}
	return byLocale["en"], nil
}

// ValidateTemplates ensures no template in the catalog references any protected data placeholder.
func ValidateTemplates() error {
	for id, locales := range catalog {
		for loc, tpl := range locales {
			combined := strings.ToLower(tpl.Subject + " " + tpl.Body)
			for _, bad := range ProtectedPlaceholders {
				if strings.Contains(combined, bad) {
					return fmt.Errorf("template %s (%s) contains forbidden placeholder %s", id, loc, bad)
				}
			}
		}
	}
	return nil
}
