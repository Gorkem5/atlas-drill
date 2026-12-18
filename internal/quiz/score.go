package quiz

import "math"

// Session keeps the running score for one round of questions.
type Session struct {
	Asked   int
	Correct int
	Total   int
	Streak  int
	Best    int // longest streak
}

// maxBonusStreak caps the multiplier at +50%.
const maxBonusStreak = 5

// Record adds a result and returns the points it was worth, including the
// streak bonus. The bonus uses the streak *before* this answer, so the first
// correct answer is never boosted.
func (s *Session) Record(r Result) int {
	s.Asked++
	bonus := 1 + 0.1*float64(min(s.Streak, maxBonusStreak))
	pts := int(math.Round(float64(r.Points) * bonus))
	if !r.Correct {
		pts = r.Points
		s.Streak = 0
	} else {
		s.Correct++
		s.Streak++
		if s.Streak > s.Best {
			s.Best = s.Streak
		}
	}
	s.Total += pts
	return pts
}

// MaxPossible is what a perfect run of n questions scores.
func MaxPossible(n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += int(math.Round(fullPoints * (1 + 0.1*float64(min(i, maxBonusStreak)))))
	}
	return total
}

// Rank gives a title for a finished round.
func Rank(total, n int) string {
	if n == 0 {
		return "Unsent Courier"
	}
	frac := float64(total) / float64(MaxPossible(n))
	switch {
	case frac >= 0.95:
		return "Royal Cartographer"
	case frac >= 0.8:
		return "Surveyor"
	case frac >= 0.6:
		return "Pathfinder"
	case frac >= 0.35:
		return "Waymarker"
	}
	return "Lost Pilgrim"
}
