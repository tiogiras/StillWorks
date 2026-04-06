package pipeline

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/shorbank/stillworks/backend/database"
)

func SendDiscordNotification(version string, link string) {
	var setting database.Setting

	result := database.DB.Where("key = ?", "discord_webhook").First(&setting)

	if result.Error != nil || setting.Value == "" {
		return
	}

	payload := map[string]string{
		"content": "😻 **Neue Unity Version verfügbar!**\nVersion: `" + version + "`\nNotes: " + link,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return
	}

	_, err = http.Post(setting.Value, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return
	}
}
