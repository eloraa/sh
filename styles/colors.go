package styles

import "math/rand"

var HighlightColors = []string{"#ff5f00", "#ffaf00", "#00afaf", "#00875f", "#d75f87"}

func GetRandomColor() string {
	return HighlightColors[rand.Intn(len(HighlightColors))]
}
