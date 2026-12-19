package database

import (
	"time"

	"go.laravel.com/date"

	"hotel/models"
)

// house is everything that makes one hotel: its words, rooms and prices.
// All four are invented. Each was a place where somebody kept a light on.
type house struct {
	models.Hotel
	kinds   []kind
	dishes  []models.Dish
	ways    []models.Way
	extras  []models.Extra
	offers  []offer
	seasons func(year int) []models.Season
	full    [13]int // of 100 rooms, by month; the first is not used
	manager string
}

// kind is a room type, the numbers on its doors and its photos.
type kind struct {
	models.RoomType
	doors     []int64
	amenities []string
	photos    []photo
}

type photo struct{ file, alt string }

// offer is a code whose days are counted from today.
type offer struct {
	models.Offer
	from, until int
}

func night(y int, m time.Month, d int) date.Date { return date.Date{Year: y, Month: m, Day: d} }

// doors are so many room numbers from the first on.
func doors(first, count int64) []int64 {
	out := make([]int64, count)
	for i := range out {
		out[i] = first + int64(i)
	}
	return out
}

func upTo(n int64) *int64 { return &n }

var houses = []house{pilots, press, weather, candles}

var pilots = house{
	Hotel: models.Hotel{
		Name: "The Pilot Station", Slug: "pilot-station", Theme: "pilot", Place: "A harbour on the west coast",
		Night: "At dusk, the pilots lit the harbour lamp.", Tagline: "The sea is the first thing you see.",
		Intro:        "This was the pilot station of Selvane harbour for a hundred and twelve years. A lamp burned in the window every night, so that whoever was still out could find the way in. The pilots are gone. We kept the lamp, and made up the beds.",
		RoomsTitle:   "Thirty-four rooms, five ways to spend the night.",
		DinnerTitle:  "Dinner is at eight, and it is whatever came in.",
		DinnerText:   "One kitchen, one menu, thirty chairs. Residents always have a table; you need only tell us by four.",
		MorningTitle: "And in the morning, there it all is.",
		Address:      "Pilot's Quay 1, Selvane Harbour", Phone: "+00 555 0134", Email: "harbour@selvane.example", CheckIn: "15:00", CheckOut: "11:00",
	},
	manager: "manager@example.com",
	full:    [13]int{0, 34, 38, 46, 58, 68, 82, 93, 95, 78, 60, 42, 52},
	kinds: []kind{
		{
			RoomType: models.RoomType{Name: "The Pilot's Suite", Slug: "pilots-suite", Bed: "One king bed", View: "Open sea", Size: 48, Sleeps: 3, Price: 42000,
				Summary:     "Two rooms and a balcony over the open water, where the harbour pilots once kept watch.",
				Description: "The pilots slept here in turns, one of them always awake at the glass. The glass is still here, and so is the view they were paid to look at.\n\nA sitting room opens onto the balcony. Behind it are the bedroom and a bathroom with a deep iron tub. We put a bottle on the table before you arrive; tell us if you would rather it were tea."},
			doors: doors(401, 3), amenities: []string{"Balcony", "Iron bathtub", "Sitting room", "Sea view", "Wool blankets", "Tea and kettle"},
			photos: []photo{{"suite-1.jpg", "A sitting room with a bottle of wine on the table, open to a balcony and the sea"}, {"suite-2.jpg", "A deep white bathtub beside a tall paned window"}},
		},
		{
			RoomType: models.RoomType{Name: "Sea room", Slug: "sea-room", Bed: "One queen bed", View: "Open sea", Size: 28, Sleeps: 2, Price: 27500,
				Summary:     "A desk, a lamp and a window that is mostly water.",
				Description: "These are the rooms people write letters from. The desk stands at the window, the window opens, and there is nothing between it and the horizon.\n\nThe evening sun comes straight in. If you sleep late, draw the heavy curtain before you go to bed."},
			doors: doors(301, 8), amenities: []string{"Sea view", "Writing desk", "Walk-in shower", "Wool blankets", "Tea and kettle"},
			photos: []photo{{"sea-1.jpg", "A lamp on a wooden desk beside a window over the sea at dusk"}, {"sea-2.jpg", "A mustard velvet cushion on white linen"}},
		},
		{
			RoomType: models.RoomType{Name: "Harbour double", Slug: "harbour-double", Bed: "One queen bed", View: "Harbour", Size: 24, Sleeps: 2, Price: 21000,
				Summary:     "Boats under the window, and a bed you will be late for breakfast in.",
				Description: "On the town side of the house, above the quay. The boats go out before six; the windows are thick and you will not hear them, but if you happen to be awake it is worth getting up for.\n\nA low lamp hangs by the bed, so one of you can read while the other sleeps."},
			doors: doors(201, 10), amenities: []string{"Harbour view", "Walk-in shower", "Wool blankets", "Tea and kettle"},
			photos: []photo{{"harbour-1.jpg", "White pillows under a low glass lamp"}, {"harbour-2.jpg", "Evening light across linen cushions"}},
		},
		{
			RoomType: models.RoomType{Name: "Twin room", Slug: "twin-room", Bed: "Two single beds", View: "Garden", Size: 24, Sleeps: 2, Price: 19500,
				Summary:     "Two proper beds, for friends, for family, and for people who kick.",
				Description: "Two full-size single beds with a lamp between them. The room looks onto the walled garden, the quietest side of the house.\n\nA cot fits by the window. Ask for it when you book, and it will be made up before you come."},
			doors: doors(101, 7), amenities: []string{"Garden view", "Walk-in shower", "Room for a cot", "Tea and kettle"},
			photos: []photo{{"twin-1.jpg", "Two white beds with a lit lamp between them"}, {"twin-2.jpg", "A striped wool cushion in morning light"}},
		},
		{
			RoomType: models.RoomType{Name: "Lamp room", Slug: "lamp-room", Bed: "One double bed", View: "Rooftops", Size: 16, Sleeps: 2, Price: 14500,
				Summary:     "The small ones under the roof, painted the blue of the last light.",
				Description: "The keeper's helpers had these. They are small, and we have not pretended otherwise: a good bed, a good lamp, a shelf for your book and blue walls that make it feel like evening all day.\n\nThe stairs are steep and the lift stops one floor below."},
			doors: doors(501, 6), amenities: []string{"Walk-in shower", "Wool blankets", "Tea and kettle"},
			photos: []photo{{"lamp-1.jpg", "A brass lamp against a deep blue wall beside a white bed"}, {"lamp-2.jpg", "White pillows against a warm wooden wall"}},
		},
	},
	dishes: []models.Dish{
		{Name: "Mussels in cider, burnt leek", Price: 1400}, {Name: "Smoked roe on rye, soured cream", Price: 1200},
		{Name: "The day's fish, brown butter, sea beet", Price: 2900}, {Name: "Lamb from the island, barley, mint", Price: 3100}, {Name: "Baked apple, hay ice cream", Price: 1100},
	},
	ways: []models.Way{
		{Title: "By boat", Text: "The ferry ties up two minutes from the door. Four crossings a day in summer, two in winter. We carry the bags."},
		{Title: "By road", Text: "The coast road ends at our gate. There is room for twelve cars behind the garden wall, and three places to charge one."},
	},
	extras: []models.Extra{
		{Name: "Breakfast", Summary: "Bread from next door, eggs, smoked fish, as long as you like.", Price: 1800, Per: models.PerGuestNight},
		{Name: "The boat out", Summary: "Two hours round the skerries with Olga, who knows where the seals are.", Price: 4500, Per: models.PerGuest},
		{Name: "A basket for the train", Summary: "Sandwiches, apples and a flask, at the door when you leave.", Price: 2400, Per: models.PerStay},
		{Name: "A place to charge the car", Summary: "Behind the garden wall, yours for the whole stay.", Price: 1200, Per: models.PerNight},
	},
	offers: []offer{
		{models.Offer{Name: "Guests who come back", Code: "AGAIN", Percent: 10, MinNights: 1}, -300, 400},
		{models.Offer{Name: "The long way round: a week or more", Code: "SEVEN", Percent: 18, MinNights: 7}, -60, 200},
		{models.Offer{Name: "Readers of the ferry paper", Code: "FERRY", Percent: 15, MinNights: 2, MaxUses: upTo(50)}, -20, 60},
		{models.Offer{Name: "Last spring's offer", Code: "MIST", Percent: 25, MinNights: 2}, -280, -200},
	},
	seasons: func(y int) []models.Season {
		return []models.Season{
			{Name: "Deep winter", FirstNight: night(y, time.January, 7), LastNight: night(y, time.March, 14), Percent: -15, MinNights: 1},
			{Name: "Summer", FirstNight: night(y, time.June, 15), LastNight: night(y, time.August, 31), Percent: 30, MinNights: 2},
			{Name: "The boat festival", FirstNight: night(y, time.July, 9), LastNight: night(y, time.July, 11), Percent: 60, MinNights: 3},
			{Name: "Christmas and New Year", FirstNight: night(y, time.December, 23), LastNight: night(y+1, time.January, 2), Percent: 45, MinNights: 3},
		}
	},
}

var press = house{
	Hotel: models.Hotel{
		Name: "The Night Press", Slug: "night-press", Theme: "press", Place: "The old town, behind the tram depot",
		Night: "By midnight, the presses were running.", Tagline: "The city, after the last edition.",
		Intro:        "Tomorrow's paper was printed here, every night but Christmas Eve, for eighty-one years. The windows were lit until the vans left at five. The presses went for scrap; the floor still has their marks, and the house still keeps late hours.",
		RoomsTitle:   "Forty-two rooms, and you may come in at any hour.",
		DinnerTitle:  "The kitchen closes when the trams do.",
		DinnerText:   "Small plates and a long bar where the typesetters had their lockers. Open until one, for residents and for whoever is still about.",
		MorningTitle: "Morning comes up over the roofs.",
		Address:      "Proof Street 14", Phone: "+00 555 0162", Email: "press@selvane.example", CheckIn: "14:00", CheckOut: "12:00",
	},
	manager: "press@example.com",
	full:    [13]int{0, 58, 66, 70, 74, 80, 76, 62, 58, 82, 84, 78, 72},
	kinds: []kind{
		{
			RoomType: models.RoomType{Name: "The Press Hall", Slug: "press-hall", Bed: "One king bed", View: "The yard", Size: 62, Sleeps: 3, Price: 38000,
				Summary:     "One great room where the machines stood, with the evening coming in at the side.",
				Description: "Six metres to the ceiling and a bed that looks lost in it. The concrete is as the presses left it. The tall window faces west, and for twenty minutes before dark it turns the whole floor orange.\n\nThe floor is heated. The sofa makes a third bed."},
			doors: doors(1, 4), amenities: []string{"Heated floor", "Sitting room", "Walk-in shower", "Record player"},
			photos: []photo{{"hall-1.jpg", "A low bed in a vast dark concrete hall, a tall window glowing orange at its side"}},
		},
		{
			RoomType: models.RoomType{Name: "Typesetter's room", Slug: "typesetters-room", Bed: "One queen bed", View: "The yard", Size: 26, Sleeps: 2, Price: 22500,
				Summary:     "Brick, bare bulbs and a bed made for people who come home late.",
				Description: "The typesetters worked by lamps hung low over the case, and so do you. The brick was black with ink; we washed it and stopped when it looked right.\n\nThe yard side is quiet. Nobody will knock before noon unless you ask."},
			doors: doors(101, 14), amenities: []string{"Walk-in shower", "Blackout curtains", "Record player", "Tea and kettle"},
			photos: []photo{{"type-1.jpg", "White pillows under two bare bulbs on a dark brick wall"}},
		},
		{
			RoomType: models.RoomType{Name: "Proof room", Slug: "proof-room", Bed: "One double bed", View: "Proof Street", Size: 21, Sleeps: 2, Price: 17500,
				Summary:     "A factory window, deep enough to sit in, over the street.",
				Description: "The proofreaders had the daylight, and the windows to go with it. Sit in the sill with a coffee and correct the city.\n\nThe tram passes until half past twelve. The glass is double; light sleepers should take the yard."},
			doors: doors(201, 24), amenities: []string{"Walk-in shower", "Writing desk", "Tea and kettle"},
			photos: []photo{{"proof-1.jpg", "A tall factory window in a dark brick room, white sheets in the corner"}, {"proof-2.jpg", "A bed with bright cushions under old paned windows"}},
		},
	},
	dishes: []models.Dish{
		{Name: "Pickled herring, potato, dill oil", Price: 1100}, {Name: "Grilled cabbage, anchovy, crumbs", Price: 1200},
		{Name: "Short rib, bone marrow, celeriac", Price: 2600}, {Name: "Mushroom dumplings in broth", Price: 1800}, {Name: "Rye cake, coffee cream", Price: 900},
	},
	ways: []models.Way{
		{Title: "By train", Text: "Twelve minutes on foot from the central station, or tram 4 to Proof Street. The door is the one with the light over it."},
		{Title: "By night", Text: "There is someone at the desk at every hour. If you land at three, so be it."},
	},
	extras: []models.Extra{
		{Name: "Breakfast, until one", Summary: "Eggs, rye bread, the papers. Served as late as you get up.", Price: 1600, Per: models.PerGuestNight},
		{Name: "A seat at the bar", Summary: "Kept for you from ten o'clock, with the first drink poured.", Price: 1800, Per: models.PerGuest},
		{Name: "Out at four", Summary: "Keep the room until four on the last day.", Price: 4500, Per: models.PerStay},
	},
	offers: []offer{
		{models.Offer{Name: "Guests who come back", Code: "AGAIN", Percent: 10, MinNights: 1}, -300, 400},
		{models.Offer{Name: "Sunday to Thursday crowd", Code: "LATE", Percent: 15, MinNights: 2}, -40, 120},
	},
	seasons: func(y int) []models.Season {
		return []models.Season{
			{Name: "High summer, when the city leaves", FirstNight: night(y, time.July, 10), LastNight: night(y, time.August, 20), Percent: -20, MinNights: 1},
			{Name: "The book fair", FirstNight: night(y, time.October, 14), LastNight: night(y, time.October, 18), Percent: 70, MinNights: 2},
			{Name: "Advent", FirstNight: night(y, time.December, 1), LastNight: night(y, time.December, 22), Percent: 20, MinNights: 1},
			{Name: "New Year", FirstNight: night(y, time.December, 30), LastNight: night(y+1, time.January, 1), Percent: 60, MinNights: 2},
		}
	},
}

var weather = house{
	Hotel: models.Hotel{
		Name: "The Weather House", Slug: "weather-house", Theme: "weather", Place: "1,640 metres up, above the cloud",
		Night: "At three, somebody was up to read the instruments.", Tagline: "Above the weather, most nights.",
		Intro:        "Every three hours, day and night, someone walked out to the box on the terrace and wrote down what the sky was doing. They did it for ninety-four years. The instruments are read from far away now. The lamp on the path still comes on at three.",
		RoomsTitle:   "Twenty-two rooms, and no curtains on the stars.",
		DinnerTitle:  "Dinner is early. So is the morning.",
		DinnerText:   "Everyone eats together at seven, at two long tables by the stove. What is served depends on who walked up with what.",
		MorningTitle: "The sun gets here first.",
		Address:      "The Observatory, Upper Selvane", Phone: "+00 555 0171", Email: "weather@selvane.example", CheckIn: "15:00", CheckOut: "10:00",
	},
	manager: "weather@example.com",
	full:    [13]int{0, 88, 94, 84, 40, 22, 48, 78, 84, 62, 38, 24, 80},
	kinds: []kind{
		{
			RoomType: models.RoomType{Name: "Observer's room", Slug: "observers-room", Bed: "One queen bed", View: "Two sides of the mountain", Size: 34, Sleeps: 3, Price: 31000,
				Summary:     "The corner room, with a chair at the window for whoever is on watch.",
				Description: "The chief observer had windows on two sides, so as to see weather coming and going. The leather chair is the one that was always there, and it has had ninety years to get comfortable.\n\nThe sofa makes a third bed. There are maps in the drawer, some of them wrong."},
			doors: doors(21, 4), amenities: []string{"Mountain view", "Armchair at the window", "Walk-in shower", "Wool blankets", "Binoculars"},
			photos: []photo{{"observer-1.jpg", "A quilted bed in a pine room with a leather armchair by an arched window"}, {"observer-2.jpg", "A bed in a pale wood room, a blue peak in the window"}},
		},
		{
			RoomType: models.RoomType{Name: "Under the roof", Slug: "under-the-roof", Bed: "One queen and one single bed", View: "The valley", Size: 30, Sleeps: 3, Price: 25500,
				Summary:     "Long, low and all of pine, with snow on the other side of the boards.",
				Description: "You sleep in the point of the roof, and when it snows you hear nothing at all. The arched window at the end looks down the valley to where the cloud usually begins.\n\nMind your head on the way to the bathroom. Everyone forgets once."},
			doors: doors(31, 8), amenities: []string{"Valley view", "Walk-in shower", "Wool blankets", "Tea and kettle"},
			photos: []photo{{"roof-1.jpg", "A bed under a steep pine ceiling, an arched window at the end"}},
		},
		{
			RoomType: models.RoomType{Name: "Night-watch room", Slug: "night-watch-room", Bed: "One double bed", View: "The path", Size: 15, Sleeps: 2, Price: 16500,
				Summary:     "Small, dark and warm, for whoever had the three o'clock reading.",
				Description: "The night watch slept in their clothes beside the door. You need not. The walls are old timber, the window is small on purpose, and the stove pipe runs through the corner.\n\nThe lamp on the path comes on at three. Some guests get up for it."},
			doors: doors(11, 10), amenities: []string{"Stove warmth", "Walk-in shower", "Wool blankets"},
			photos: []photo{{"watch-1.jpg", "A dark timber room, snow in its two small windows"}, {"watch-2.jpg", "A lamp over a bed against red-brown boards"}},
		},
	},
	dishes: []models.Dish{
		{Name: "Barley soup, smoked ham", Price: 900}, {Name: "Cheese from the summer farm, pickles", Price: 1100},
		{Name: "Venison, juniper, red cabbage", Price: 2800}, {Name: "Buckwheat noodles, brown butter, sage", Price: 1900}, {Name: "Pancakes, cloudberries", Price: 1000},
	},
	ways: []models.Way{
		{Title: "By cable", Text: "The cabin goes up every twenty minutes until six. After that, ring: somebody will come down for you."},
		{Title: "On foot", Text: "Three hours from the village by the marked path, in summer. We send the bags up by cable, so you need only carry lunch."},
	},
	extras: []models.Extra{
		{Name: "Half board", Summary: "Breakfast, and dinner at the long table.", Price: 4800, Per: models.PerGuestNight},
		{Name: "The three o'clock reading", Summary: "We wake you. There is cocoa, and the box on the terrace.", Price: 500, Per: models.PerGuest},
		{Name: "Snowshoes", Summary: "Yours for the stay, with the good map.", Price: 1900, Per: models.PerGuest},
	},
	offers: []offer{
		{models.Offer{Name: "Guests who come back", Code: "AGAIN", Percent: 10, MinNights: 1}, -300, 400},
		{models.Offer{Name: "Between the snows", Code: "MUD", Percent: 20, MinNights: 2}, -30, 180},
	},
	seasons: func(y int) []models.Season {
		return []models.Season{
			{Name: "Snow", FirstNight: night(y, time.January, 3), LastNight: night(y, time.March, 20), Percent: 35, MinNights: 2},
			{Name: "Between the snows", FirstNight: night(y, time.April, 20), LastNight: night(y, time.June, 10), Percent: -25, MinNights: 1},
			{Name: "The shooting stars", FirstNight: night(y, time.August, 10), LastNight: night(y, time.August, 14), Percent: 40, MinNights: 2},
			{Name: "Christmas and New Year", FirstNight: night(y, time.December, 22), LastNight: night(y+1, time.January, 2), Percent: 55, MinNights: 3},
		}
	},
}

var candles = house{
	Hotel: models.Hotel{
		Name: "The Candle Barn", Slug: "candle-barn", Theme: "candle", Place: "Among the vines, an hour inland",
		Night: "Before dawn, candles between the vines.", Tagline: "Where the frost is kept away by hand.",
		Intro:        "On the coldest nights of April the whole village carries candles into the vineyard, hundreds of them, and sits up until the sun takes over. They were kept in this barn. The vines still need them, some years. If it happens while you are here, we will wake you, and you may carry one.",
		RoomsTitle:   "Eighteen rooms around one yard.",
		DinnerTitle:  "One table, lit the way you would expect.",
		DinnerText:   "Dinner is at half past seven and lasts as long as the candles. The wine is from the slope you can see from your chair.",
		MorningTitle: "By breakfast, the frost has gone.",
		Address:      "Long Row, Lower Selvane", Phone: "+00 555 0189", Email: "barn@selvane.example", CheckIn: "15:00", CheckOut: "11:00",
	},
	manager: "barn@example.com",
	full:    [13]int{0, 18, 24, 44, 70, 76, 80, 84, 86, 94, 80, 36, 40},
	kinds: []kind{
		{
			RoomType: models.RoomType{Name: "The Hay Loft", Slug: "hay-loft", Bed: "One king bed", View: "The vines", Size: 46, Sleeps: 3, Price: 34000,
				Summary:     "Old beams, a fire of your own, and the swallows next door.",
				Description: "The hay went out and a fireplace came in. The beams are the barn's own, and the bed stands where the warmth gathers.\n\nWe lay the fire before you come. The basket is filled each afternoon; there is no need to be careful with it."},
			doors: doors(1, 3), amenities: []string{"Open fire", "Vineyard view", "Sitting room", "Wool blankets"},
			photos: []photo{{"loft-1.jpg", "A fireplace between heavy roof beams, a bed with a wool throw in front of it"}},
		},
		{
			RoomType: models.RoomType{Name: "Vintner's room", Slug: "vintners-room", Bed: "One queen bed", View: "The yard", Size: 24, Sleeps: 2, Price: 21500,
				Summary:     "White walls, a checked blanket and the morning on the floorboards.",
				Description: "Plain in the way that takes some doing. The vintner's family slept along this side because the sun gets here first, and at harvest that mattered.\n\nAt harvest you may hear the tractor at six. The rest of the year you will hear the hens."},
			doors: doors(11, 9), amenities: []string{"Yard view", "Walk-in shower", "Wool blankets", "Tea and kettle"},
			photos: []photo{{"vintner-1.jpg", "A bed with a checked blanket in a bright white room, sun on the dark floor"}, {"vintner-2.jpg", "Cushions on a bed under a window, a lamp on either side"}},
		},
		{
			RoomType: models.RoomType{Name: "The Pickers' room", Slug: "pickers-room", Bed: "Two double beds", View: "The orchard", Size: 29, Sleeps: 3, Price: 18500,
				Summary:     "Two iron beds, where the harvest help used to sleep six.",
				Description: "The pickers came for three weeks each September and slept where they could. There are only two beds now, and they are much better ones.\n\nGood for friends, and for families with a child who will not be told."},
			doors: doors(21, 6), amenities: []string{"Orchard view", "Walk-in shower", "Room for a cot", "Tea and kettle"},
			photos: []photo{{"beds-1.jpg", "Two iron beds with white linen in a panelled room with tall windows"}},
		},
	},
	dishes: []models.Dish{
		{Name: "Goat's cheese baked in vine leaves", Price: 1200}, {Name: "Bean soup, new oil", Price: 900},
		{Name: "Duck, sour grapes, potato cake", Price: 2700}, {Name: "Pumpkin, chestnut, brown sage", Price: 1900}, {Name: "Pears in red wine", Price: 900},
	},
	ways: []models.Way{
		{Title: "By train", Text: "The small train stops at Lower Selvane four times a day. Say which one, and the van will be there."},
		{Title: "By road", Text: "An hour from the coast, the last ten minutes between the vines. Drive slowly: so do the tractors."},
	},
	extras: []models.Extra{
		{Name: "Breakfast in the yard", Summary: "Under the walnut tree, or in the kitchen when it is cold.", Price: 1700, Per: models.PerGuestNight},
		{Name: "Down to the cellar", Summary: "An hour, five glasses, and an honest opinion of each year.", Price: 3200, Per: models.PerGuest},
		{Name: "Six bottles to take home", Summary: "In the boot of your car, or posted.", Price: 7800, Per: models.PerStay},
	},
	offers: []offer{
		{models.Offer{Name: "Guests who come back", Code: "AGAIN", Percent: 10, MinNights: 1}, -300, 400},
		{models.Offer{Name: "Come in the quiet months", Code: "FROST", Percent: 25, MinNights: 2}, -50, 90},
	},
	seasons: func(y int) []models.Season {
		return []models.Season{
			{Name: "The quiet months", FirstNight: night(y, time.January, 3), LastNight: night(y, time.March, 10), Percent: -30, MinNights: 1},
			{Name: "Blossom", FirstNight: night(y, time.April, 10), LastNight: night(y, time.May, 20), Percent: 10, MinNights: 1},
			{Name: "Harvest", FirstNight: night(y, time.September, 5), LastNight: night(y, time.October, 5), Percent: 35, MinNights: 2},
		}
	},
}
