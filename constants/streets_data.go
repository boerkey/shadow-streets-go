package constants

import "shadow-streets/models"

const (
	STREET_ID_SMOKEHAVEN   = 1
	STREET_ID_VEIL_BAZAAR  = 2
	STREET_ID_THE_SHALLOWS = 3
	STREET_ID_NOIR_PASSAGE = 4
)

var Streets = []models.StreetData{
	{ID: STREET_ID_SMOKEHAVEN, Name: "Smokehaven", LocationX: -1, LocationY: 1, EconomicBonus: 0.3},
	{ID: STREET_ID_VEIL_BAZAAR, Name: "Veil Bazaar", LocationX: 1, LocationY: 1, EconomicBonus: 0.3},
	{ID: STREET_ID_THE_SHALLOWS, Name: "The Shallows", LocationX: -1, LocationY: -1, StatGainBonus: 0.2},
	{ID: STREET_ID_NOIR_PASSAGE, Name: "Noir Passage", LocationX: 1, LocationY: -1, MoneyGainBonus: 0.2},
}

// LOCATION_SUFFIXES contains atmospheric nouns to add flavor to street names
// These will be randomly selected and appended to street names for fights
var LOCATION_SUFFIXES = []string{
	// Commercial/Business
	"Docks",
	"Market",
	"Plaza",
	"Square",
	"Mall",
	"Arcade",
	"Bazaar",
	"Exchange",
	"Hub",
	"Center",
	
	// Religious/Cultural
	"Church",
	"Cathedral",
	"Temple",
	"Shrine",
	"Chapel",
	"Monastery",
	"Sanctuary",
	"Cemetery",
	"Graveyard",
	"Mausoleum",
	
	// Industrial/Urban
	"Factory",
	"Warehouse",
	"Foundry",
	"Mill",
	"Plant",
	"Yard",
	"Depot",
	"Terminal",
	"Station",
	"Junction",
	
	// Entertainment/Nightlife
	"Club",
	"Bar",
	"Pub",
	"Tavern",
	"Casino",
	"Theater",
	"Cinema",
	"Arena",
	"Stadium",
	"Lounge",
	
	// Residential/Living
	"Apartments",
	"Tenements",
	"Projects",
	"Complex",
	"Towers",
	"Heights",
	"Gardens",
	"Court",
	"Manor",
	"Estate",
	
	// Underground/Hidden
	"Tunnels",
	"Sewers",
	"Catacombs",
	"Underground",
	"Basement",
	"Cellar",
	"Bunker",
	"Vault",
	"Caves",
	"Caverns",
	
	// Transportation
	"Bridge",
	"Overpass",
	"Underpass",
	"Subway",
	"Metro",
	"Port",
	"Harbor",
	"Pier",
	"Wharf",
	"Marina",
	
	// Nature/Parks
	"Park",
	"Gardens",
	"Grove",
	"Woods",
	"Forest",
	"Lake",
	"River",
	"Creek",
	"Pond",
	"Reservoir",
	
	// Government/Official
	"Hall",
	"Building",
	"Office",
	"Courthouse",
	"Precinct",
	"Headquarters",
	"Bureau",
	"Agency",
	"Ministry",
	"Embassy",
	
	// Medical/Services
	"Hospital",
	"Clinic",
	"Infirmary",
	"Pharmacy",
	"Laboratory",
	"Institute",
	"University",
	"School",
	"Library",
	"Museum",
	
	// Mysterious/Atmospheric
	"Ruins",
	"Wreckage",
	"Remains",
	"Outpost",
	"Hideout",
	"Lair",
	"Den",
	"Nest",
	"Stronghold",
	"Fortress",
	
	// Weather/Environment
	"Fog",
	"Mist",
	"Shadows",
	"Darkness",
	"Gloom",
	"Haze",
	"Smoke",
	"Steam",
	"Rain",
	"Storm",
	
	// Street Elements
	"Alley",
	"Corner",
	"Crossroads",
	"Intersection",
	"Sidewalk",
	"Rooftop",
	"Balcony",
	"Stairwell",
	"Corridor",
	"Passage",
}
