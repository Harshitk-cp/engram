package contradiction

import "strings"

// polarityMarkers are lexical cues that flip the meaning of an otherwise similar statement
var polarityMarkers = []string{
	" not ", "n't", " no ", " never", " neither ", " nor ", " none ",
	"non-", " non ", "anti-", "cannot", " can't",
	"dislike", " hate", " avoid", "reject", "refus", " opposed", "stopped ", " quit ",
}

// hasPolarityMarker reports whether text carries a negation/antonym cue.
func hasPolarityMarker(text string) bool {
	t := " " + strings.ToLower(text) + " "
	for _, m := range polarityMarkers {
		if strings.Contains(t, m) {
			return true
		}
	}
	return false
}

// PolarityConflict reports whether a and b carry opposite polarity — one negates
// (or uses an antonym cue) and the other does not
func PolarityConflict(a, b string) bool {
	return hasPolarityMarker(a) != hasPolarityMarker(b)
}
