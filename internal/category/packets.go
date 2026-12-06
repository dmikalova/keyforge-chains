package category

import (
	"slices"

	"github.com/dmikalova/keyforge-data/card"
)

// temporaryPackets are the packets with a name that we made up: the
// reference card text is not known yet. They are never a category.
var temporaryPackets = set("Grey Monks", "Shards")

// packetGroup is the cards of one Menagerie packet: entry indexes in order,
// and the packet name.
type packetGroup struct {
	name    string
	members []int
}

// packetGroups returns the Menagerie packets with 4 or more cards. The
// cards of a packet are the card titles of its rule model (card.Packet):
// the cards that count as evidence, and the member cards without weight,
// which come with the packet too. A trait feature names no card. A packet
// without a rule model, or with a temporary name, has no group.
func (c *Catalog) packetGroups(ps []card.Packet) []packetGroup {
	byTitle := map[string][]int{}
	for i, e := range c.Entries {
		if !e.Reference {
			byTitle[e.Card.Title] = append(byTitle[e.Card.Title], i)
		}
	}

	var out []packetGroup

	for _, p := range ps {
		if p.Confidence == "none" || p.MinScore == 0 || temporaryPackets[p.Name] {
			continue
		}

		var members []int

		for _, f := range p.Cards {
			for _, t := range append([]string{f.Title}, f.AnyOf...) {
				for _, i := range byTitle[t] {
					if !slices.Contains(members, i) {
						members = append(members, i)
					}
				}
			}
		}

		if len(members) < 4 {
			continue
		}

		slices.Sort(members)
		out = append(out, packetGroup{name: p.Name, members: members})
	}

	return out
}
