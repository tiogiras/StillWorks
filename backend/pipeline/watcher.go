package pipeline

import (
	"encoding/xml"
	"log"
	"net/http"
	"strings"

	"github.com/shorbank/stillworks/backend/database"
)

type Rss struct {
	Items []Item `xml:"channel>item"`
}

type Item struct {
	Title   string `xml:"title"`
	Link    string `xml:"link"`
	PubDate string `xml:"pubDate"`
}

func CheckForNewReleases() {
	resp, err := http.Get("https://unity.com/releases/editor/releases.xml")
	if err != nil {
		log.Println("Fehler beim Abrufen der Unity-Releases:", err)
		return
	}
	defer resp.Body.Close()

	var rss Rss
	xml.NewDecoder(resp.Body).Decode(&rss)

	for _, item := range rss.Items {
		isLTS := strings.Contains(item.Title, "LTS")
		version := strings.TrimPrefix(item.Title, "Unity ")

		var release database.UnityRelease
		result := database.DB.Where("version = ?", version).First(&release)

		if result.Error != nil {
			newRelease := database.UnityRelease{
				Version:     version,
				Url:         item.Link,
				IsLTS:       isLTS,
				ReleaseDate: item.PubDate,
			}
			database.DB.Create(&newRelease)

			log.Printf("NEUE VERSION GEFUNDEN: %s (%s)", version, item.PubDate)

			BroadcastUpdate("new_release")
			SendDiscordNotification(version, item.Link)
		}
	}
}
