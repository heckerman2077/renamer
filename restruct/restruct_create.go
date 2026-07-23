// Package restruct is a library to "restructure" a string
package restruct

import (
	"regexp"
)

// Restruct for restructure/restructuring a string
// since all members are of reference type, this type struct is passed by value
type Restruct struct {
	re               *regexp.Regexp
	parsedTemplate   []parsedTemplateElem
	unparsedTemplate string
}

// CreateRestruct creates and initializes a Restruct type
func CreateRestruct(reString, template string) (Restruct, error) {
	re, err := regexp.Compile(reString)
	if err != nil {
		return Restruct{}, err
	}

	parsedTemplate, err := parseTemplate(template)
	if err != nil {
		return Restruct{}, err
	}

	return Restruct{re, parsedTemplate, template}, nil
}

func (r Restruct) GetTemplate() string {
	return r.unparsedTemplate
}

func (r Restruct) GetRE() string {
	return r.re.String()
}
