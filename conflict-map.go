package challenge

import (
	"fmt"
	"time"
)

type ZonedSession struct {
	ID       string
	Start    string // local datetime
	End      string // local datetime
	Timezone string // "±HH:MM"
}

func BuildConflictMap(sessions []ZonedSession) map[string][]string {
	result := map[string][]string{}
	for i := 0; i < len(sessions); i++ {
		startA, _ := time.Parse("2006-01-02 15:04-07:00", sessions[i].Start+sessions[i].Timezone)
		fmt.Println("startA:", startA)
		endA, _ := time.Parse("2006-01-02 15:04-07:00", sessions[i].End+sessions[i].Timezone)
		fmt.Println("endA:", endA)
		for j := i + 1; j < len(sessions); j++ {
			startB, _ := time.Parse("2006-01-02 15:04-07:00", sessions[j].Start+sessions[j].Timezone)
			endB, _ := time.Parse("2006-01-02 15:04-07:00", sessions[j].End+sessions[j].Timezone)
			fmt.Println("startB:", startB)
			fmt.Println("endB:", endB)
			if startA.Before(endB) && endA.After(startB) {
				result[sessions[i].ID] = append(result[sessions[i].ID], sessions[j].ID)
				result[sessions[j].ID] = append(result[sessions[j].ID], sessions[i].ID)
			}
		}
	}
	return result
}

// func main() {
// 	sessions := []ZonedSession{
// 		{ID: "1", Start: "2026-06-02 02:00", End: "2026-06-02 04:00", Timezone: "+00:00"}, // 02:00-04:00 UTC
// 		{ID: "2", Start: "2026-06-02 04:00", End: "2026-06-02 06:00", Timezone: "+00:00"}, // 04:00-06:00 UTC
// 		{ID: "3", Start: "2026-06-02 03:00", End: "2026-06-02 04:30", Timezone: "+02:00"}, // 01:00-02:30 UTC
// 		{ID: "4", Start: "2026-06-01 23:00", End: "2026-06-02 01:00", Timezone: "-04:00"}, // 03:00-05:00 UTC
// 	}
// 	fmt.Println((BuildConflictMap(sessions)))
// }
