package calendar

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sbondCo/Watcharr/domain"
	"github.com/sbondCo/Watcharr/router"
)

type TokenAuthenticator interface {
	Authenticate(token string) (uint, error)
}

func (r *Router) AddPublicICSRoute(auth TokenAuthenticator) {
	r.br.Router.GET("/calendar/ics", func(c *gin.Context) {
		token := strings.TrimSpace(c.Query("token"))
		if token == "" {
			token = strings.TrimSpace(c.Query("apiKey"))
		}
		if token == "" {
			h := c.GetHeader("Authorization")
			if strings.HasPrefix(h, "Bearer ") {
				token = strings.TrimPrefix(h, "Bearer ")
			}
		}
		if token == "" || auth == nil {
			c.JSON(http.StatusUnauthorized, router.ErrorResponse{Error: "missing calendar token"})
			return
		}
		userId, err := auth.Authenticate(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, router.ErrorResponse{Error: "invalid calendar token"})
			return
		}

		now := time.Now().UTC()
		startDate := now.AddDate(0, 0, -7).Format("2006-01-02")
		endDate := now.AddDate(0, 0, 90).Format("2006-01-02")

		req := domain.CalendarRequest{
			Start:  startDate,
			End:    endDate,
			Filter: domain.CalendarFilterLibrary,
			Type:   domain.CalendarTypeAll,
		}
		events, err := r.s.GetEvents(userId, req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, router.ErrorResponse{Error: "failed to generate calendar feed"})
			return
		}

		ics := GenerateICS(events)
		c.Header("Content-Type", "text/calendar; charset=utf-8")
		c.Header("Content-Disposition", `inline; filename="watcharr-calendar.ics"`)
		c.String(http.StatusOK, ics)
	})
}

func escapeICSText(val string) string {
	val = strings.ReplaceAll(val, "\\", "\\\\")
	val = strings.ReplaceAll(val, "\r\n", "\\n")
	val = strings.ReplaceAll(val, "\n", "\\n")
	val = strings.ReplaceAll(val, ",", "\\,")
	val = strings.ReplaceAll(val, ";", "\\;")
	return val
}

func GenerateICS(events []domain.CalendarEvent) string {
	nowStamp := time.Now().UTC().Format("20060102T150405Z")
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//Watcharr//Release Calendar//EN\r\n")
	b.WriteString("X-WR-CALNAME:Watcharr Releases\r\n")
	b.WriteString("CALSCALE:GREGORIAN\r\n")
	b.WriteString("METHOD:PUBLISH\r\n")

	for _, ev := range events {
		if ev.ReleaseDate == "" {
			continue
		}
		parsed, err := time.Parse("2006-01-02", ev.ReleaseDate)
		if err != nil {
			continue
		}
		dtStart := parsed.Format("20060102")
		dtEnd := parsed.AddDate(0, 0, 1).Format("20060102")

		summary := ev.Title
		if ev.MediaType == "tv" && ev.EpisodeNumber > 0 {
			season := ev.SeasonNumber
			if season <= 0 {
				season = 1
			}
			summary = fmt.Sprintf("%s S%02dE%02d", ev.Title, season, ev.EpisodeNumber)
			if ev.EpisodeName != "" {
				summary += " - " + ev.EpisodeName
			}
		}

		b.WriteString("BEGIN:VEVENT\r\n")
		b.WriteString(fmt.Sprintf("UID:watcharr-%s-%s@watcharr.local\r\n", ev.ID, dtStart))
		b.WriteString(fmt.Sprintf("DTSTAMP:%s\r\n", nowStamp))
		b.WriteString(fmt.Sprintf("DTSTART;VALUE=DATE:%s\r\n", dtStart))
		b.WriteString(fmt.Sprintf("DTEND;VALUE=DATE:%s\r\n", dtEnd))
		b.WriteString(fmt.Sprintf("SUMMARY:%s\r\n", escapeICSText(summary)))
		if ev.Overview != "" {
			b.WriteString(fmt.Sprintf("DESCRIPTION:%s\r\n", escapeICSText(ev.Overview)))
		}
		b.WriteString("END:VEVENT\r\n")
	}

	b.WriteString("END:VCALENDAR\r\n")
	return b.String()
}
