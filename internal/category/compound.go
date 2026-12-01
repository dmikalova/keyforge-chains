package category

import "strings"

// The limits of the compound categories.
const (
	// impliedShare is the share of a trait's cards in one house from which
	// the house and trait pair says no more than the trait ("Brobnar
	// Giants"). Such a pair is never an answer.
	impliedShare = 0.9
	// MinTypeKeyword is how many cards a type and keyword pair needs to be
	// an answer.
	MinTypeKeyword = 10
)

// compoundFacts returns the compound categories of a card: house and type,
// house and trait, and type and keyword.
func (c *Catalog) compoundFacts(
	house, typ string,
	traits []string,
	keywords map[string]int,
) []fact {
	var out []fact

	typeName := c.label("types", typ)

	if house != "" && typ != "" {
		out = append(out, fact{
			family:  HouseType,
			value:   house + "." + typ,
			label:   c.label("houses", house) + " " + strings.ToLower(plural(typeName)),
			parents: []string{"house:" + house, "type:" + typ},
		})
	}

	for _, t := range traits {
		if house == "" {
			break
		}

		out = append(out, fact{
			family:  HouseTrait,
			value:   house + "." + t,
			label:   c.label("houses", house) + " " + plural(c.label("traits", t)),
			parents: []string{"house:" + house, "trait:" + t},
		})
	}

	for k := range keywords {
		if typ == "" {
			break
		}

		out = append(out, fact{
			family:  TypeKeyword,
			value:   typ + "." + k,
			label:   plural(typeName) + " with " + titleCase(k),
			parents: []string{"type:" + typ, "keyword:" + k},
		})
	}

	return out
}

// linkCompounds sets the parents of each compound category, and marks the
// pairs that are never an answer: an implied house and trait pair, and a
// type and keyword pair with fewer than MinTypeKeyword cards.
func (c *Catalog) linkCompounds(info map[string]fact) {
	for i := range c.Categories {
		cat := &c.Categories[i]

		f := info[cat.Key]
		if len(f.parents) != 2 {
			continue
		}

		for _, p := range f.parents {
			if j, ok := c.byKey[p]; ok {
				cat.Parents = append(cat.Parents, j)
			}
		}

		if len(cat.Parents) != 2 {
			cat.NoAnswer = true

			continue
		}

		switch cat.Family {
		case HouseTrait:
			trait := c.Categories[cat.Parents[1]]
			if float64(len(cat.Members)) >= impliedShare*float64(len(trait.Members)) {
				cat.NoAnswer = true
			}
		case TypeKeyword:
			if len(cat.Members) < MinTypeKeyword {
				cat.NoAnswer = true
			}
		}
	}
}

// plural returns the plural of a name: "Thief" is "Thieves", "Witch" is
// "Witches", "Faerie" is "Faeries". "Horseman" is "Horsemen" and "Human" is "Humans".
func plural(s string) string {
	lower := strings.ToLower(s)

	switch {
	case s == "":
		return s
	case strings.HasSuffix(lower, "eman") || strings.HasSuffix(lower, "sman"):
		// "Horseman" is "Horsemen", but "Human" is "Humans".

		return s[:len(s)-3] + "men"
	case strings.HasSuffix(lower, "f"):
		return s[:len(s)-1] + "ves"
	case strings.HasSuffix(lower, "ch") || strings.HasSuffix(lower, "sh") ||
		strings.HasSuffix(lower, "s") || strings.HasSuffix(lower, "x"):
		return s + "es"
	case strings.HasSuffix(lower, "y") && len(lower) > 1 && !strings.ContainsRune("aeiou", rune(lower[len(lower)-2])):
		return s[:len(s)-1] + "ies"
	default:
		return s + "s"
	}
}

// Plural returns the plural of a name, as the labels use it.
func Plural(s string) string { return plural(s) }
