package markdown

import (
	"sort"
	"strings"
)

// The GitHub shortcodes used by the recipes. Unknown shortcodes are left
// untouched, matching the previous extension's behaviour.
var emojiShortcodes = map[string]string{
	"bacon":               "🥓",
	"bell_pepper":         "🫑",
	"black_circle":        "⚫",
	"bread":               "🍞",
	"broccoli":            "🥦",
	"butter":              "🧈",
	"cheese":              "🧀",
	"chicken":             "🐔",
	"chocolate_bar":       "🍫",
	"clinking_glasses":    "🥂",
	"coffee":              "☕",
	"cow":                 "🐮",
	"cucumber":            "🥒",
	"curry":               "🍛",
	"cut_of_meat":         "🥩",
	"droplet":             "💧",
	"egg":                 "🥚",
	"fish":                "🐟",
	"flatbread":           "🫓",
	"garlic":              "🧄",
	"heavy_plus_sign":     "➕",
	"herb":                "🌿",
	"honey_pot":           "🍯",
	"hot_pepper":          "🌶️",
	"icecream":            "🍦",
	"leafy_green":         "🥬",
	"leaves":              "🍃",
	"lemon":               "🍋",
	"milk_glass":          "🥛",
	"mushroom":            "🍄",
	"oil_drum":            "🛢️",
	"olive":               "🫒",
	"onion":               "🧅",
	"potato":              "🥔",
	"poultry_leg":         "🍗",
	"red_circle":          "🔴",
	"salt":                "🧂",
	"seedling":            "🌱",
	"shallow_pan_of_food": "🥘",
	"spaghetti":           "🍝",
	"tomato":              "🍅",
	"white_circle":        "⚪",
	"wood":                "🪵",
}

var emojiReplacer = newEmojiReplacer()

func newEmojiReplacer() *strings.Replacer {
	names := make([]string, 0, len(emojiShortcodes))
	for name := range emojiShortcodes {
		names = append(names, name)
	}
	sort.Strings(names)

	pairs := make([]string, 0, len(names)*2)
	for _, name := range names {
		pairs = append(pairs, ":"+name+":", emojiShortcodes[name])
	}

	return strings.NewReplacer(pairs...)
}

func expandEmoji(source []byte) []byte {
	return []byte(emojiReplacer.Replace(string(source)))
}
