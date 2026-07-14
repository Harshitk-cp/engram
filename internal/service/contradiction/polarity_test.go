package contradiction

import "testing"

func TestPolarityConflict(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		// Opposite polarity — the class pure cosine misses.
		{"I am vegetarian", "I am non-vegetarian", true},
		{"I am vegetarian", "I am not vegetarian", true},
		{"Likes paneer", "Dislikes paneer", true},
		{"I no longer eat meat", "I eat meat", true},
		{"User avoids sugar", "User eats sugar", true},

		// Same polarity — must NOT block reinforcement.
		{"I am not vegetarian", "I am non-vegetarian", false}, // both negated
		{"Likes paneer", "Loves paneer", false},               // both positive
		{"I don't like coffee", "I don't like coffee", false}, // identical, both negated
		{"User prefers dark mode", "User always uses dark mode", false},
	}
	for _, c := range cases {
		if got := PolarityConflict(c.a, c.b); got != c.want {
			t.Errorf("PolarityConflict(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
