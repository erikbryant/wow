package shoppingconfig

import (
	"github.com/erikbryant/wow/internal/common"
	"github.com/erikbryant/wow/internal/wowitem"
)

type UserConfig struct {
	AppearancePriceMax       int64
	AppearancePriceInSetMax  int64
	ArbitrageProfitMin       int64
	BattlePetPriceResellMax  int64
	BattlePetPriceUnownedMax int64
	BattlePetPriceUpsellMax  int64
	ProfitToDisplayMin       int64
	RecipePriceMax           int64
	ToyPriceMax              int64

	UsefulGoods map[int64]int64
	SkipPets    map[int64]struct{}
}

func New(wi *wowitem.Persistence) *UserConfig {
	//bagPriceMax := common.Coppers(100, 0, 0)
	//reagentBagPriceMax := common.Coppers(100, 0, 0)

	userConfig := UserConfig{
		AppearancePriceMax:       common.Coppers(50, 0, 0),
		AppearancePriceInSetMax:  common.Coppers(1000, 0, 0),
		ArbitrageProfitMin:       common.Coppers(0, 50, 0),
		BattlePetPriceResellMax:  common.Coppers(100, 0, 0),
		BattlePetPriceUnownedMax: common.Coppers(100, 0, 0),
		BattlePetPriceUpsellMax:  common.Coppers(1, 0, 0),
		ProfitToDisplayMin:       common.Coppers(30, 0, 0),
		RecipePriceMax:           common.Coppers(19, 0, 0),
		ToyPriceMax:              common.Coppers(400, 0, 0),

		// UsefulGoods are useful items I want, if the price is right
		// If the item name fails to match wi.Search will print a warning
		// the user can then come in here and fix the name.
		UsefulGoods: map[int64]int64{
			// Bags
			wi.Search("Weavercloth Bag").ID():              common.Coppers(40, 0, 0), // 34 slot
			wi.Search("Azureweave Expedition Pack").ID():   common.Coppers(40, 0, 0), // 34 slot
			wi.Search("Imbued Bright Linen Backpack").ID(): common.Coppers(40, 0, 0), // 36 slot
			wi.Search("Duskweave Bag").ID():                common.Coppers(40, 0, 0), // 36 slot
			wi.Search("Sunfire Silk Backpack").ID():        common.Coppers(40, 0, 0), // 38 slot

			// Reagent bags
			//wi.Search("Chronocloth Reagent Bag").ID():      reagentBagPriceMax, // 36 slot
			//wi.Search("Weavercloth Reagent Bag").ID():      reagentBagPriceMax, // 36 slot
			//wi.Search("Dawnweave Reagent Bag").ID():        reagentBagPriceMax, // 38 slot
			//wi.Search("Bright Linen Reagent Satchel").ID(): reagentBagPriceMax, // 38 slot
			//wi.Search("Arcanoweave Reagent Rucksack").ID(): reagentBagPriceMax, // 40 slot

			// Fun weapon appearances
			wi.Search("Tyrhold Broadsword").ID():          common.Coppers(3000, 0, 0),
			wi.Search("Kickback 5000").ID():               common.Coppers(3000, 0, 0),
			wi.Search("Extreme-Impact Hole Puncher").ID(): common.Coppers(3000, 0, 0),

			// Appearance set appearances
			wi.Search("Tyrhold Visage").ID(): common.Coppers(2000, 0, 0),
		},

		// SkipPets holds SpeciesID of pets that do not resell well
		SkipPets: map[int64]struct{}{
			1385: {}, // Albino Chimaeraling
			1706: {}, // Ashmaw Cub
			1150: {}, // Ashstone Core
			1934: {}, // Benax
			1965: {}, // Blightbreath
			1964: {}, // Blood Boil
			1963: {}, // Boneshard
			4489: {}, // Bouncer
			4537: {}, // Chester
			1662: {}, // Cinder Pup
			2087: {}, // Cinderweb Recluse
			191:  {}, // Clockwork Rocket Bot
			1149: {}, // Corefire Imp
			1205: {}, // Direhorn Runt
			119:  {}, // Father Winter's Helper
			1545: {}, // Firewing
			1442: {}, // Ghastly Kid
			1147: {}, // Harbinger of Flame
			2916: {}, // Hungry Burrower
			2089: {}, // Infernal Pyreclaw
			1687: {}, // Left Shark
			4647: {}, // Mr. DELVER
			1568: {}, // Puddle Terror
			1907: {}, // Pygmy Owl
			340:  {}, // Sea Pony
			162:  {}, // Sinister Squashling
			1628: {}, // Sister of Temptation
			200:  {}, // Spring Rabbit
			3006: {}, // Stoneskin Dredwing Pup
			211:  {}, // Strand Crawler
			2088: {}, // Surger
			1434: {}, // Sun Sproutling
			1570: {}, // Sunfire Kaliri
			117:  {}, // Tiny Snowman
			251:  {}, // Toxic Wasteling
			1394: {}, // Weebomination
			118:  {}, // Winter Reindeer
			120:  {}, // Winter's Little Helper
			153:  {}, // Wolpertinger

			// Battle pets for Stephen that we are currently full-up on
			74:   {}, // Albino Snake
			52:   {}, // Ancona Chicken
			75:   {}, // Black Kingsnake
			3013: {}, // Bloodlouse Larva
			2086: {}, // Blazehound
			1753: {}, // Bleakwater Jelly
			145:  {}, // Blue Dragonhawk Hatchling
			1152: {}, // Chrominius
			2909: {}, // Cloudfeather Fledgling
			2091: {}, // Corrupted Blood
			1752: {}, // Crispin
			1153: {}, // Death Talon Whelpguard
			1720: {}, // Emmigosa
			2090: {}, // Faceless Mindlasher
			1802: {}, // Fetid Waveling
			847:  {}, // Fishy
			1961: {}, // G0-R41-0N Ultratonk
			1143: {}, // Giant Bone Spider
			142:  {}, // Golden Dragonhawk Hatchling
			3064: {}, // Larion Cub
			1623: {}, // Leviathan Hatchling
			2468: {}, // Laughing Stonekin
			2959: {}, // Micromancer
			1156: {}, // Mini Mindslayer
			43:   {}, // Orange Tabby Cat
			175:  {}, // Phoenix Hatchling
			2798: {}, // Plagueborn Slime
			1233: {}, // Pocket Reaver
			2525: {}, // Redridge Tarantula
			1804: {}, // Risen Saber Kitten
			51:   {}, // Senegal
			90:   {}, // Smolderweb Hatchling
			1966: {}, // Soulbroken Whelpling
			1146: {}, // Stitched Pup
			1721: {}, // Stormborne Whelpling
			2092: {}, // Unstable Tendril
			1151: {}, // Untamed Hatchling
			1921: {}, // Untethered Wyrmling
			4506: {}, // Violet Sporbit
			2839: {}, // Void-Scarred Hare
			1968: {}, // Wicked Soul
			1959: {}, // Winter Rageling
			140:  {}, // Yellow Moth
			1180: {}, // Zandalari Kneebiter
			1213: {}, // Zandalari Toenibbler
		},
	}

	return &userConfig
}
