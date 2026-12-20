package graph

import (
	"github.com/stretchr/testify/assert"
	"html/template"
	"testing"
)

func Test_parseSupSub(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		expected template.HTML
	}{
		{name: "simple", text: "Hello World", expected: "Hello World"},
		{name: "sub1", text: "G_{0}", expected: "G<span style=\"font-size:70%;baseline-shift:sub\">0</span>"},
		{name: "sub1", text: "G_{a>1}", expected: "G<span style=\"font-size:70%;baseline-shift:sub\">a&gt;1</span>"},
		{name: "sub-", text: "G_0", expected: "G_0"},
		{name: "sub2", text: "G_{min}", expected: "G<span style=\"font-size:70%;baseline-shift:sub\">min</span>"},
		{name: "sup1", text: "G^{0}", expected: "G<span style=\"font-size:70%;baseline-shift:super\">0</span>"},
		{name: "sup1", text: "G^{a<1}", expected: "G<span style=\"font-size:70%;baseline-shift:super\">a&lt;1</span>"},
		{name: "sup-", text: "G^0", expected: "G^0"},
		{name: "sup2", text: "G^{min}", expected: "G<span style=\"font-size:70%;baseline-shift:super\">min</span>"},
		{name: "subErr", text: "G_{min", expected: "Gmin"},
		{name: "supErr", text: "G^{min", expected: "Gmin"},

		{name: "supErr", text: "$x", expected: "<span style=\"font-style: italic;font-family: 'Times New Roman', Times, serif;\">x</span>"},

		{name: "LaTeX", text: "Test: G^{0}", expected: "Test: G<span style=\"font-size:70%;baseline-shift:super\">0</span>"},
		{name: "LaTeX2", text: "Test: $G$", expected: "Test: <span style=\"font-style: italic;font-family: 'Times New Roman', Times, serif;\">G</span>"},
		{name: "LaTeX2", text: "Test: $G<1$", expected: "Test: <span style=\"font-style: italic;font-family: 'Times New Roman', Times, serif;\">G&lt;1</span>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, ParseSupSub(tt.text))
		})
	}
}

func Test_unicodeToLaTeX(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{name: "simple", text: "Hello World", want: "Hello World"},
		{name: "latex", text: "$L=100mA$", want: "$L=100mA$"},
		{name: "latex2", text: "$R=100Ω$", want: "$R=100\\Omega$"},
		{name: "latex3", text: "$R=100$Ω", want: "$R=100$$\\Omega$"},
		{name: "latex4", text: "R=100Ω", want: "R$=$100$\\Omega$"},
		{name: "double", text: "ωτ", want: "$\\omega$$\\tau$"},
		{name: "double2", text: "(ωτ)", want: "($\\omega$$\\tau$)"},
		{name: "sub", text: "G₀", want: "G$_{0}$"},
		{name: "sub2", text: "$G₀$", want: "$G_{0}$"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, unicodeToLaTeX(tt.text), "unicodeToLaTeX(%v)", tt.text)
		})
	}
}
