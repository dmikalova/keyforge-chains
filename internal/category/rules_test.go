package category

import "testing"

// realCard is a real card's title and text, from keyforge-data.
type realCard struct {
	title, text string
}

// rulesCases are 3 real cards that each rules term matches, and 3 real cards
// that it must not match. The negatives use the word in another sense, in
// reminder text, or a near word ("already", "unforge", "unstun").
var rulesCases = []struct {
	term     string
	pos, neg []realCard
}{
	{
		"archive",
		[]realCard{
			{
				"Old Boomy",
				"After Reap: Reveal cards from the top of your deck until you reveal a Brobnar card or choose to stop. Deal 2 damage to Old Boomy if a Brobnar card was revealed. Archive each card revealed this way.",
			},
			{
				"Press Gang",
				"Play: Make a token creature. If an enemy creature was destroyed this turn, archive Press Gang.",
			},
			{"Banish", "Play: Put an enemy creature into your opponent’s archives."},
		},
		[]realCard{
			{
				"Beanstalk",
				"Friendly Giant creatures enter play ready.\nAction: Search your deck and discard pile for a Giant creature, reveal it, and put it into your hand.",
			},
			{
				"Grumpus Tamer",
				"After Reap: Search your deck and discard pile for a War Grumpus and add it to your hand. Then, shuffle your deck.",
			},
			{
				"Hallafest",
				"Play: Search your deck and discard pile for up to 4 Bräkken cards with different names. Reveal those cards and put them into your hand. Shuffle your deck. Gain chains equal to the number of cards put into your hand in this way.",
			},
		},
	},
	{
		"purge",
		[]realCard{
			{
				"Igon the Green",
				"Destroyed: Purge Igon the Green. Return an Igon the Terrible from your discard pile to your hand.",
			},
			{
				"Igon the Terrible",
				"Play: If Igon the Green has not been purged, destroy Igon the Terrible.\nAfter Fight: Steal 1 Æmber.",
			},
			{
				"Annihilation Ritual",
				"When a creature would enter a discard pile from play, it is purged instead.",
			},
		},
		[]realCard{
			{"Armored Spikes", "This creature gets +2 armor and gains hazardous 2."},
			{
				"Incite Violence",
				"Play: For the remainder of the turn, each friendly creature gains splash-attack 1.",
			},
			{"Tremor", "Play: Stun a creature and each of its neighbors."},
		},
	},
	{
		"stun",
		[]realCard{
			{
				"1-2 Punch",
				"Play: Stun an enemy creature. If that creature was already stunned, destroy it instead.",
			},
			{"Smaaash", "Play: Stun a creature."},
			{"Tremor", "Play: Stun a creature and each of its neighbors."},
		},
		[]realCard{{"Clear Mind", "Play: Unstun each friendly creature."},
			{"Bestiarii Urso", "Play/Reap: You may unstun a creature."},
			{"Anger", "Play: Ready and fight with a friendly creature."}},
	},
	{
		"ward",
		[]realCard{
			{"Pride", "After Reap: Ward each friendly Sin creature."},
			{
				"Mender",
				"Play/After Reap: Purge a card from a discard pile. Fully heal and ward each Robot creature.",
			},
			{
				"Soultender",
				"Play/After Reap: Move each Æmber from each Specter creature to the common supply. Fully heal and ward each Specter creature.",
			},
		},
		[]realCard{
			{
				"Curse of Cowardice",
				"Treachery.\nAt the end of your turn, if you did not use any creatures to fight this turn, lose 2 Æmber. If there are no friendly creatures in play, destroy Curse of Cowardice.",
			},
			{
				"Lifeward",
				"Omni: Destroy Lifeward. Your opponent cannot play creatures during their next turn.",
			},
			{
				"Æmberling",
				"Æmberling cannot reap.\nYou may spend Æmberling as if it were Æmber in your pool. (Discard it, ignoring wards.)",
			},
		},
	},
	{
		"enrage",
		[]realCard{
			{
				"Berserker",
				"Berserker enters play ready and enraged.\nAfter Fight: Destroy Berserker.",
			},
			{"Brawl In", "Play: Make 2 token creatures. Enrage them."},
			{"Cacophonous Riot", "Play: Ready and enrage a creature and each of its neighbors."},
		},
		[]realCard{
			{"Autocannon", "After a creature enters play, deal 1 damage to it."},
			{
				"Into the Fray",
				"Play: For the remainder of the turn, a friendly Brobnar creature gains, “Fight: Ready this creature.”",
			},
			{"Troll", "After Reap: Troll heals 3 damage."},
		},
	},
	{
		"exhaust",
		[]realCard{
			{
				"The Flex",
				"Play: Choose a ready friendly Brobnar creature. Exhaust it and gain Æmber equal to half its power (rounding down the gain).",
			},
			{
				"Überking Tablets",
				"Action: Ready or exhaust a creature. If you do, deal 2 damage to that creature.",
			},
			{
				"Lord Invidius",
				"Elusive.\nWhile Lord Invidius is in the center of your battleline, it gains, “After Reap: Take control of an enemy flank creature and exhaust it. While under your control, it belongs to house Dis.”",
			},
		},
		[]realCard{
			{
				"Replicator",
				"After Reap: Resolve the after reap effect of another creature in play as if you controlled that creature. (That creature does not exhaust.)",
			},
			{
				"General Sherman",
				"General Sherman deals no damage when fighting.\nPlay: Purge each other creature. If General Sherman leaves play, return to play each creature purged this way (exhausted and under its owner’s control).",
			},
			{
				"Awakened Titan",
				"Enhance discard discard discard.\nTaunt.\nAwakened Titan cannot ready unless you are haunted.",
			},
		},
	},
	{
		"ready",
		[]realCard{
			{"Alaka", "If you have used a creature to fight this turn, Alaka enters play ready."},
			{"Anger", "Play: Ready and fight with a friendly creature."},
			{
				"Awakened Titan",
				"Enhance discard discard discard.\nTaunt.\nAwakened Titan cannot ready unless you are haunted.",
			},
		},
		[]realCard{
			{
				"1-2 Punch",
				"Play: Stun an enemy creature. If that creature was already stunned, destroy it instead.",
			},
			{
				"Grat Tattuu",
				"Enhance Brobnar Brobnar. (These icons have already been added to cards in your deck.)\nEach other friendly Brobnar creature gets +2 power.",
			},
			{
				"Rowdy Skald",
				"Enhance Æmber damage damage. (These icons have already been added to cards in your deck.)",
			},
		},
	},
	{
		"search",
		[]realCard{
			{
				"Beanstalk",
				"Friendly Giant creatures enter play ready.\nAction: Search your deck and discard pile for a Giant creature, reveal it, and put it into your hand.",
			},
			{
				"Grumpus Tamer",
				"After Reap: Search your deck and discard pile for a War Grumpus and add it to your hand. Then, shuffle your deck.",
			},
			{
				"Hallafest",
				"Play: Search your deck and discard pile for up to 4 Bräkken cards with different names. Reveal those cards and put them into your hand. Shuffle your deck. Gain chains equal to the number of cards put into your hand in this way.",
			},
		},
		[]realCard{
			{
				"Xeno-Fiend",
				"After Fight: Look at the top 3 cards of your deck. Put 1 into your hand and 1\u00a0on the bottom of your deck.\nDestroyed: Steal 1 Æmber.",
			},
			{
				"Flea Market",
				"Action: Look at a random card in your opponent’s hand. You may give your opponent 1 Æmber. If you do, play that card as if it were yours.",
			},
			{
				"Suggestion Box",
				"This creature gains, “After Reap:\u00a0Look at the top 5 cards of your deck. Add 1 to your hand and discard the others.”",
			},
		},
	},
	{
		"forgekey",
		[]realCard{
			{"Bilgum Avalanche", "After you forge a key, deal 2 damage to each enemy creature."},
			{
				"Forgemaster Og",
				"After a player forges a key, they lose all of their remaining Æmber.",
			},
			{
				"Might Makes Right",
				"Play: You may destroy any number of friendly creatures with total power of 25 or more. If you do, forge a key at no cost.",
			},
		},
		[]realCard{
			{
				"Art Project",
				"Play: Unforge an opponent’s key. If you do, purge Art Project, and your opponent draws 10 cards.",
			},
			{
				"Groundbreaking Discovery",
				"Play: If you control Dr. Verokter, Rooftop Laboratory, and Reckless Experimentation, destroy each card in play, unforge an opponent’s key, and purge Groundbreaking Discovery.",
			},
			{
				"Sample Collection",
				"Play: Put an enemy creature into your archives for each key your opponent has forged. If any of these creatures leave your archives, they are put into their owner’s hand instead.",
			},
		},
	},
	{
		"chains",
		[]realCard{
			{"Ballcano", "Play: Deal 4 damage to each creature. Gain 2 chains."},
			{"Coward’s End", "Play: Destroy each undamaged creature. Gain 3 chains."},
			{
				"Hallafest",
				"Play: Search your deck and discard pile for up to 4 Bräkken cards with different names. Reveal those cards and put them into your hand. Shuffle your deck. Gain chains equal to the number of cards put into your hand in this way.",
			},
		},
		[]realCard{
			{"Autocannon", "After a creature enters play, deal 1 damage to it."},
			{
				"Into the Fray",
				"Play: For the remainder of the turn, a friendly Brobnar creature gains, “Fight: Ready this creature.”",
			},
			{"Troll", "After Reap: Troll heals 3 damage."},
		},
	},
	{
		"flank",
		[]realCard{
			{
				"Berserker Slam",
				"Play: Deal 4 damage to a flank creature. If this damage destroys that creature, its controller loses 1 Æmber.",
			},
			{"Brammo", "Play: Deal 2 damage to each enemy flank creature."},
			{"Groggins", "When Groggins is used to fight,\nit can only attack flank creatures."},
		},
		[]realCard{
			{
				"Bingle Bangbang",
				"Before Fight: Deal 5 damage to each neighbor of the creature Bingle Bangbang fights.",
			},
			{
				"Born to Rock",
				"Each friendly Brobnar creature gets +1 power for each of its Brobnar neighbors.",
			},
			{"Cacophonous Riot", "Play: Ready and enrage a creature and each of its neighbors."},
		},
	},
	{
		"neighbor",
		[]realCard{
			{
				"Bingle Bangbang",
				"Before Fight: Deal 5 damage to each neighbor of the creature Bingle Bangbang fights.",
			},
			{
				"Born to Rock",
				"Each friendly Brobnar creature gets +1 power for each of its Brobnar neighbors.",
			},
			{"Cacophonous Riot", "Play: Ready and enrage a creature and each of its neighbors."},
		},
		[]realCard{
			{
				"Crogg the Clumsy",
				"Splash-attack 2. (When this creature attacks, also deal 2 damage to each of the attacked creature’s neighbors.)",
			},
			{
				"Grumpus",
				"Splash-attack 1. (When this creature attacks, also deal 1 damage to each of the attacked creature’s neighbors).",
			},
			{
				"Pitlord",
				"Taunt. (This creature’s neighbors cannot be attacked unless they have taunt.)\nWhile Pitlord is in play you must choose Dis as your active house.",
			},
		},
	},
	{
		"tide",
		[]realCard{
			{
				"Austeralis Seaborg",
				"{tide} Reap: Deal 2 damage to a creature. If this damage destroys that creature, raise the tide.",
			},
			{
				"Bilgewarden",
				"{tide} Play/Reap: If the tide is high, your opponent raises the tide. Otherwise, you raise the tide.",
			},
			{
				"Binary Moray",
				"{tide} After you raise the tide, ready Binary Moray.\n{tide} After your opponent raises the tide, exhaust Binary Moray.\nReap: Archive a card.",
			},
		},
		[]realCard{
			{"Anger", "Play: Ready and fight with a friendly creature."},
			{
				"Incensed",
				"Play: For the remainder of the turn, each friendly creature gains, “After Fight: Gain 1 Æmber.”",
			},
			{
				"Tireless Crocag",
				"Versatile. (This card may be used as if it belonged to the active house.)\nTireless Crocag cannot reap.\nIf there are no enemy creatures, destroy Tireless Crocag.",
			},
		},
	},
	{
		"shuffle",
		[]realCard{
			{
				"Grumpus Tamer",
				"After Reap: Search your deck and discard pile for a War Grumpus and add it to your hand. Then, shuffle your deck.",
			},
			{
				"Hallafest",
				"Play: Search your deck and discard pile for up to 4 Bräkken cards with different names. Reveal those cards and put them into your hand. Shuffle your deck. Gain chains equal to the number of cards put into your hand in this way.",
			},
			{
				"Improvised Aviation",
				"Play: The next creature you play this turn enters play ready. Until the end of your turn it gains, ”After Fight: Shuffle an artifact from play into its owner’s deck.”",
			},
		},
		[]realCard{
			{
				"Awakened Titan",
				"Enhance discard discard discard.\nTaunt.\nAwakened Titan cannot ready unless you are haunted.",
			},
			{"Irestaff", "Action: Enrage a creature. Give that creature a +1 power counter."},
			{
				"Überking Tablets",
				"Action: Ready or exhaust a creature. If you do, deal 2 damage to that creature.",
			},
		},
	},
	{
		"repeat",
		[]realCard{
			{
				"Fiery Jark",
				"Play: Destroy an enemy creature and a friendly creature. You may repeat this effect as many times as you like, as long as it is possible to repeat the entire effect.",
			},
			{
				"A Fair Game",
				"Play: Discard the top card of your opponent’s deck and reveal their hand. You gain 1 Æmber for each card of the discarded card’s house revealed this way. Your opponent repeats the preceding effect on you.",
			},
			{
				"Delta P",
				"Play: Destroy an enemy creature. If your opponent controls more creatures than you, repeat this effect.",
			},
		},
		[]realCard{
			{
				"One Stood Against Many",
				"Play: Ready and fight with a friendly creature 3 times, each time against a different enemy creature. Resolve these fights one at a time.",
			},
			{
				"Ask Again Later",
				"Each time your opponent chooses their active house, they must name a house on your identity card. Reveal the top card of your deck. If the revealed card does not match the named house, fulfill Ask Again Later.",
			},
			{"Autocannon", "After a creature enters play, deal 1 damage to it."},
		},
	},
	{
		"powercounter",
		[]realCard{
			{"Alaka’s Brew", "Play: Give a creature two +1 power counters."},
			{"Chieftain’s Brew", "Play: Give a creature two +1 power counters."},
			{
				"Cirrus Mace",
				"Action: Give a creature two +1 power counters. Deal 2 damage to each of that creature’s neighbors.",
			},
		},
		[]realCard{
			{
				"The Big One",
				"After a creature is played, put a fuse counter on The Big One.\nIf there are 10 or more fuse counters on The Big One, destroy each creature and artifact.",
			},
			{
				"Wretched Doll",
				"Action: If there is a doom counter in play, destroy each creature with a doom counter. Otherwise, put a doom counter on a creature.",
			},
			{
				"Envoy of Ekwirrĕ",
				"After Reap: Swap Envoy of Ekwirrĕ with one of its neighbors. Also swap all Æmber, damage, counters, and upgrades on these creatures.",
			},
		},
	},
	{
		"token",
		[]realCard{
			{"Brawl In", "Play: Make 2 token creatures. Enrage them."},
			{
				"Endless Hordes",
				"Play: For each enemy creature, make a token creature, ready it, and have it fight that enemy creature, ignoring taunt. Resolve these fights one at a time.",
			},
			{
				"Feats of Strength",
				"Play: For the remainder of the turn, each time an enemy creature is destroyed in a fight, make a token creature.",
			},
		},
		[]realCard{
			{"Avid Collecting", "Play: Return a friendly token creature to your hand."},
			{
				"Gĕzdrutyŏ the Arcane",
				"Action: Steal 2 Æmber. Flip Gĕzdrutyŏ the Arcane facedown (it becomes a token creature).",
			},
			{"Market Crash", "Play: Destroy each non-token creature. Gain 2 chains."},
		},
	},
	{
		"returnhand",
		[]realCard{
			{
				"Drummernaut",
				"Play/After Fight/After Reap: Return another friendly Giant creature to your hand.",
			},
			{
				"Harmal Atoon",
				"Each other friendly Brobnar creature gains, “Destroyed: Return this creature to its owner’s hand.”",
			},
			{
				"Igon the Green",
				"Destroyed: Purge Igon the Green. Return an Igon the Terrible from your discard pile to your hand.",
			},
		},
		[]realCard{
			{
				"Beanstalk",
				"Friendly Giant creatures enter play ready.\nAction: Search your deck and discard pile for a Giant creature, reveal it, and put it into your hand.",
			},
			{
				"Brawling Grounds",
				"Omni: For the remainder of the turn, each time a creature is destroyed in a fight, its controller discards a random card from their hand.",
			},
			{
				"Grumpus Tamer",
				"After Reap: Search your deck and discard pile for a War Grumpus and add it to your hand. Then, shuffle your deck.",
			},
		},
	},
	{
		"keycost",
		[]realCard{
			{
				"Grump Buggy",
				"Your opponent’s keys cost +1 Æmber for each friendly creature with power 5 or higher.\nYour keys cost +1 Æmber for each enemy creature with power 5 or higher.",
			},
			{
				"Iron Obelisk",
				"Your opponent’s keys cost +1 Æmber for each friendly damaged Brobnar creature.",
			},
			{
				"Strength Within",
				"Enhance damage damage.\nThis creature gains, “Your opponent’s keys cost +1 Æmber for each damage on this creature.”",
			},
		},
		[]realCard{
			{
				"Might Makes Right",
				"Play: You may destroy any number of friendly creatures with total power of 25 or more. If you do, forge a key at no cost.",
			},
			{
				"Obsidian Forge",
				"Action: Destroy any number of friendly creatures. You may forge a key at +6 Æmber current cost, reduced by 1 Æmber for each creature destroyed this way. If you forge a key this way, destroy Obsidian Forge.",
			},
			{
				"Relativity Imp",
				"You cannot forge more than 2 keys each turn.\nAfter you forge a key during your “forge a key” step, you may forge another key at current cost.",
			},
		},
	},
	{
		"destroy",
		[]realCard{
			{
				"1-2 Punch",
				"Play: Stun an enemy creature. If that creature was already stunned, destroy it instead.",
			},
			{
				"Berserker",
				"Berserker enters play ready and enraged.\nAfter Fight: Destroy Berserker.",
			},
			{
				"Berserker Slam",
				"Play: Deal 4 damage to a flank creature. If this damage destroys that creature, its controller loses 1 Æmber.",
			},
		},
		[]realCard{
			{
				"Treok, The Wise",
				"After Reap: Choose a creature. Until the start of your next turn, that creature gains invulnerable. (It cannot be destroyed or dealt damage.)",
			},
			{
				"Sir Bevor",
				"Poison. (Any damage dealt by this creature’s power during a fight destroys the damaged creature.)",
			},
			{
				"Macis Asp",
				"Skirmish. (When you use this creature to fight, it is dealt no damage in return.)\nPoison. (Any damage dealt by this creature’s power during a fight destroys the damaged creature.)",
			},
		},
	},
	{
		"discard",
		[]realCard{
			{
				"Awakened Titan",
				"Enhance discard discard discard.\nTaunt.\nAwakened Titan cannot ready unless you are haunted.",
			},
			{
				"Beanstalk",
				"Friendly Giant creatures enter play ready.\nAction: Search your deck and discard pile for a Giant creature, reveal it, and put it into your hand.",
			},
			{
				"Belcher",
				"Action: Discard cards from the top of your deck until you discard a creature or run out of cards. If you discarded a creature this way, deal damage equal to the discarded creature’s power to an enemy creature.",
			},
		},
		[]realCard{
			{
				"The Grim Reaper",
				"If you are haunted, The Grim Reaper enters play ready. (You are haunted if there are 10 or more cards in your discard pile.)\nAfter Reap: Purge an enemy creature and a friendly creature.",
			},
			{
				"Skippy Timehog",
				"Play: Your opponent cannot use any cards during their next turn. (Cards can still be played and discarded.)",
			},
			{
				"Æmberling",
				"Æmberling cannot reap.\nYou may spend Æmberling as if it were Æmber in your pool. (Discard it, ignoring wards.)",
			},
		},
	},
	{
		"foreach",
		[]realCard{
			{
				"Born to Rock",
				"Each friendly Brobnar creature gets +1 power for each of its Brobnar neighbors.",
			},
			{
				"Cybergiant Rig",
				"This creature gains, “At the end of your turn, remove a +1 power counter from this creature.”\nPlay: Fully heal this creature and give it a +1 power counter for each damage healed.",
			},
			{
				"Endless Hordes",
				"Play: For each enemy creature, make a token creature, ready it, and have it fight that enemy creature, ignoring taunt. Resolve these fights one at a time.",
			},
		},
		[]realCard{
			{
				"Ancient Battleground",
				"Each friendly creature cannot reap and gains, “After Fight: Gain 1 Æmber.”",
			},
			{"Ballcano", "Play: Deal 4 damage to each creature. Gain 2 chains."},
			{"Banner of Battle", "Each friendly creature gets +1 power."},
		},
	},
}

func TestRulesTermsOnRealCards(t *testing.T) {
	byValue := map[string]rulesTerm{}
	for _, rt := range rulesTerms {
		byValue[rt.value] = rt
	}

	if len(rulesCases) != len(rulesTerms) {
		t.Fatalf("%d cases for %d terms", len(rulesCases), len(rulesTerms))
	}

	for _, tc := range rulesCases {
		rt, ok := byValue[tc.term]
		if !ok {
			t.Fatalf("no term %s", tc.term)
		}

		if len(tc.pos) != 3 || len(tc.neg) != 3 {
			t.Errorf("%s: %d positives, %d negatives", tc.term, len(tc.pos), len(tc.neg))
		}

		for _, c := range tc.pos {
			if !rt.re.MatchString(rulesText(c.text)) {
				t.Errorf("%s does not match %s", tc.term, c.title)
			}
		}

		for _, c := range tc.neg {
			if rt.re.MatchString(rulesText(c.text)) {
				t.Errorf("%s matches %s", tc.term, c.title)
			}
		}
	}
}
