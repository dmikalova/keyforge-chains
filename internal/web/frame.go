package web

import (
	"fmt"

	"github.com/a-h/templ"
	"github.com/dmikalova/mklv-ui/layout"
)

// Description is the description of the home page.
const Description = "Sort 16 KeyForge cards into 4 groups of 4 that have a link. A new puzzle every day, with a share grid for your result."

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
			ImageType: "image/webp",
		},
		Middle:   layout.DateNavBar(v.Nav.DateNav()),
		Feedback: templ.Attributes{"data-puzzle": v.ID},
		Head:     layout.JSONLD(layout.WebSite("KeyForge Chains", SiteURL+"/", Description, "")),
	}

	// Today's page was made for the zone that the server knew. tz.js loads it
	// again at once if the local day of the reader is another day.
	if v.Path == "/" {
		p.TZDay = v.Nav.Today.Format("2006-01-02")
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

// firstRow is the number of tiles in the first row of the grid.
const firstRow = 4

// tileImgAttrs returns the attributes of the image of a tile. All 16 card
// images share the bandwidth on a slow phone. The first row gets a high
// priority and the other rows a low one, so the first row, with the largest
// image of the page, does not wait for the others.
func tileImgAttrs(first bool) templ.Attributes {
	if first {
		return templ.Attributes{"fetchpriority": "high"}
	}

	return templ.Attributes{"fetchpriority": "low"}
}
