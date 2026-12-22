package views

import "github.com/a-h/templ"

// A phone's keyboard changes a name it doesn't know, or a skill's, to a word
// it does as soon as a space follows ("Eabha", "barani"), so fields for them
// say to leave what's typed alone.
var (
	// searchTyped is for a search: names, skills or levels, in any case.
	searchTyped = templ.Attributes{"autocorrect": "off", "autocapitalize": "off", "spellcheck": "false"}
	// nameTyped is for a person's or club's name, each word starting with a capital.
	nameTyped = templ.Attributes{"autocorrect": "off", "autocapitalize": "words", "spellcheck": "false"}
)
