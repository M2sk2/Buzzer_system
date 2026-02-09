package The_Show

import (
	"database/sql"
	"fmt"
	"sort"
)

// Player struct matches your DB schema
type Player struct {
	ID          int
	Username    string
	TotalPoints int
}

// TeamPair represents the calculated pair before saving
type TeamPair struct {
	Player1 Player
	Player2 Player
}

// CreateBalancedTeams handles the High/Low logic
// 1. Fetch all players
// 2. Sort them by points
// 3. Pair 1st with Last, 2nd with 2nd-to-Last...
func CreateBalancedTeams(players []Player) ([]TeamPair, *Player) {
	// 1. Sort Players Descending (Highest Points First)
	sort.Slice(players, func(i, j int) bool {
		return players[i].TotalPoints > players[j].TotalPoints
	})

	var teams []TeamPair
	var leftover *Player // To handle odd numbers of players

	// 2. The Two-Pointer Algorithm
	left := 0                 // Pointer to Highest Rank
	right := len(players) - 1 // Pointer to Lowest Rank

	for left < right {
		// Create the Pair
		newTeam := TeamPair{
			Player1: players[left],
			Player2: players[right],
		}
		teams = append(teams, newTeam)

		// Move pointers inward
		left++
		right--
	}

	// 3. Handle Odd Number of Players
	// If left == right, one person is left in the middle (average rank)
	if left == right {
		leftover = &players[left]
	}

	return teams, leftover
}

// ---------------------------------------------------------
// USAGE EXAMPLE (Mocking the DB Call)
// ---------------------------------------------------------
func main() {
	// Mock Data: Imagine this came from: SELECT * FROM players ORDER BY total_season_points DESC
	allPlayers := []Player{
		{1, "Ahmed (Pro)", 1200},
		{2, "Sarah (Good)", 900},
		{3, "Khalid (Avg)", 600},
		{4, "Omar (New)", 100},
		{5, "Mona (New)", 50},
		// Note: 5 players = Odd number, so Khalid should be left over
	}

	pairs, leftover := CreateBalancedTeams(allPlayers)

	// Print Results
	fmt.Println("--- Episode Teams ---")
	for i, team := range pairs {
		fmt.Printf("Team %d: %s (%d pts) & %s (%d pts)\n",
			i+1, team.Player1.Username, team.Player1.TotalPoints,
			team.Player2.Username, team.Player2.TotalPoints)
	}

	if leftover != nil {
		fmt.Printf("\n!!! Leftover Player: %s (Needs a partner or a Bot) !!!\n", leftover.Username)
	}
}
func SaveTeamsToDB(db *sql.DB, episodeID int, teams []TeamPair) error {
	query := `INSERT INTO teams (episode_id, player_1_id, player_2_id) VALUES ($1, $2, $3)`

	for _, team := range teams {
		_, err := db.Exec(query, episodeID, team.Player1.ID, team.Player2.ID)
		if err != nil {
			return err
		}
	}
	return nil
}
