package web

import (
	"fmt"

	"github.com/a-h/templ"
	"github.com/dmikalova/mklv-ui/layout"
)

// Description is the description of the home page.
const Description = "Sort 16 KeyForge cards into 4 groups of 4. A new puzzle every day."

// frame returns the part of the page shell that the puzzle page gives: the
// title, the canonical path, the link preview and the date navigation.
func frame(v PageView) layout.Page {
	p := layout.Page{
		FullTitle:   v.Title(),
		Description: v.Description(),
		Path:        v.Path,
		OG: layout.OG{
			Title:     v.Title(),
			Image:     SiteURL + OGImageURL(v.ID),
			ImageType: "image/jpeg",
			ImageAlt:  "KeyForge Chains: three cards of the puzzle",
		},
		Middle:   layout.DateNavBar(v.Nav.DateNav()),
		Feedback: templ.Attributes{"data-puzzle": v.ID},
	}

	return p
}

// Description is the page description. A day page names its day, so each
// day has its own description.
func (v PageView) Description() string {
	switch {
	case v.Daily() && !v.Nav.IsToday():
		return fmt.Sprintf(
			"KeyForge Chains #%d, the puzzle of %s. Sort 16 KeyForge cards into 4 groups of 4.",
			v.Number, v.Day.Format("Monday, January 2, 2006"),
		)
	case !v.Daily():
		return "A random KeyForge Chains puzzle. Sort 16 KeyForge cards into 4 groups of 4."
	default:
		return Description
	}
}
