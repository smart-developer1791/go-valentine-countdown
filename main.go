package main

import (
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
)

type DailyContent struct {
	Quote      Quote  `json:"quote"`
	Fact       string `json:"fact"`
	Idea       string `json:"idea"`
	Japanese   string `json:"japanese"`
	Romanji    string `json:"romanji"`
	DayOfYear  int    `json:"day_of_year"`
}

type Quote struct {
	Text   string `json:"text"`
	Author string `json:"author"`
}

type CountdownInfo struct {
	TargetYear     int   `json:"target_year"`
	DaysLeft       int   `json:"days_left"`
	HoursLeft      int   `json:"hours_left"`
	MinutesLeft    int   `json:"minutes_left"`
	SecondsLeft    int   `json:"seconds_left"`
	TotalSeconds   int64 `json:"total_seconds"`
	IsValentineDay bool  `json:"is_valentine_day"`
}

var quotes = []Quote{
	{Text: "Love is composed of a single soul inhabiting two bodies.", Author: "Aristotle"},
	{Text: "The best thing to hold onto in life is each other.", Author: "Audrey Hepburn"},
	{Text: "You know you're in love when you can't fall asleep because reality is finally better than your dreams.", Author: "Dr. Seuss"},
	{Text: "Love is not about how many days, months, or years you have been together. Love is about how much you love each other every single day.", Author: "Unknown"},
	{Text: "In all the world, there is no heart for me like yours. In all the world, there is no love for you like mine.", Author: "Maya Angelou"},
	{Text: "Love recognizes no barriers. It jumps hurdles, leaps fences, penetrates walls to arrive at its destination full of hope.", Author: "Maya Angelou"},
	{Text: "The greatest thing you'll ever learn is just to love and be loved in return.", Author: "Eden Ahbez"},
	{Text: "Love is when the other person's happiness is more important than your own.", Author: "H. Jackson Brown Jr."},
	{Text: "To love and be loved is to feel the sun from both sides.", Author: "David Viscott"},
	{Text: "Love is a friendship set to music.", Author: "Joseph Campbell"},
	{Text: "Where there is love there is life.", Author: "Mahatma Gandhi"},
	{Text: "The only thing we never get enough of is love; and the only thing we never give enough of is love.", Author: "Henry Miller"},
	{Text: "Love is the flower you've got to let grow.", Author: "John Lennon"},
	{Text: "Being deeply loved by someone gives you strength, while loving someone deeply gives you courage.", Author: "Lao Tzu"},
	{Text: "Love is like the wind, you can't see it but you can feel it.", Author: "Nicholas Sparks"},
}

var japaneseQuotes = []struct {
	Japanese string
	Romanji  string
}{
	{Japanese: "愛してる", Romanji: "Aishiteru - I love you"},
	{Japanese: "大好き", Romanji: "Daisuki - I really like you"},
	{Japanese: "一目惚れ", Romanji: "Hitomebore - Love at first sight"},
	{Japanese: "恋に落ちる", Romanji: "Koi ni ochiru - To fall in love"},
	{Japanese: "運命の人", Romanji: "Unmei no hito - Destined person"},
	{Japanese: "永遠の愛", Romanji: "Eien no ai - Eternal love"},
	{Japanese: "心から愛してる", Romanji: "Kokoro kara aishiteru - I love you from my heart"},
	{Japanese: "ずっと一緒にいたい", Romanji: "Zutto issho ni itai - I want to be with you forever"},
	{Japanese: "あなたは私の全て", Romanji: "Anata wa watashi no subete - You are my everything"},
	{Japanese: "二人でいると幸せ", Romanji: "Futari de iru to shiawase - Happy when we're together"},
	{Japanese: "恋しい", Romanji: "Koishii - I miss you (romantically)"},
	{Japanese: "君がいないと寂しい", Romanji: "Kimi ga inai to sabishii - Lonely without you"},
	{Japanese: "あなたに会いたい", Romanji: "Anata ni aitai - I want to see you"},
	{Japanese: "愛は永遠に", Romanji: "Ai wa eien ni - Love is forever"},
	{Japanese: "心と心", Romanji: "Kokoro to kokoro - Heart to heart"},
}

var facts = []string{
	"Valentine's Day is celebrated in Japan, but women give chocolates to men, not the other way around!",
	"In Japan, there's also 'White Day' on March 14th when men return the favor with gifts.",
	"The heart shape is associated with love because the silphium plant seed was heart-shaped and used as a contraceptive.",
	"About 150 million Valentine's Day cards are exchanged annually, making it the second most popular card-sending holiday.",
	"The oldest known Valentine's card dates back to 1415, written by the Duke of Orleans.",
	"Red roses are the traditional flower of love because they were the favorite flower of Venus, goddess of love.",
	"In Finland, Valentine's Day is called 'Friend's Day' and is about celebrating friendships.",
	"Teachers receive the most Valentine's Day cards, followed by children, mothers, and wives.",
	"About 9 million people buy Valentine's Day gifts for their pets!",
	"The phrase 'wearing your heart on your sleeve' comes from a medieval tradition.",
	"In Japan, 'Giri-choco' (obligation chocolate) is given to male coworkers and friends.",
	"Cupid, the symbol of Valentine's Day, is the son of Venus in Roman mythology.",
	"The first Valentine's Day box of chocolates was introduced by Richard Cadbury in 1868.",
	"In South Korea, the 14th of every month is a love-related holiday!",
	"Over $2 billion is spent on Valentine's Day flowers each year in the US alone.",
}

var ideas = []string{
	"Write a heartfelt love letter by hand with your favorite pen.",
	"Plan a surprise picnic under the cherry blossoms (hanami style)!",
	"Create a photo album of your favorite memories together.",
	"Cook a romantic Japanese dinner at home - try making heart-shaped onigiri!",
	"Watch the sunrise together from a scenic spot.",
	"Make homemade chocolates - it's a Japanese Valentine's tradition!",
	"Create a playlist of songs that remind you of each other.",
	"Plan a day trip to somewhere neither of you has been.",
	"Write 52 reasons why you love them on cards for the whole year.",
	"Have a movie marathon of your favorite romantic films.",
	"Take a pottery class together and make matching cups.",
	"Create a scrapbook of your relationship journey.",
	"Plan a stargazing date with hot chocolate.",
	"Write haiku poems for each other in Japanese style.",
	"Make paper cranes (origami) together - 1000 cranes for a wish!",
}

func main() {
	rand.Seed(time.Now().UnixNano())

	engine := html.New("./templates", ".html")
	app := fiber.New(fiber.Config{
		Views: engine,
	})

	app.Get("/", handleIndex)
	app.Get("/api/countdown", handleCountdown)
	app.Get("/api/daily", handleDailyContent)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Valentine Countdown running on http://localhost:%s", port)
	log.Fatal(app.Listen(":" + port))
}

func handleIndex(c *fiber.Ctx) error {
	return c.Render("index", fiber.Map{})
}

func getTargetValentine() time.Time {
	now := time.Now()
	currentYear := now.Year()
	
	// Valentine's Day of current year
	valentine := time.Date(currentYear, 2, 14, 0, 0, 0, 0, time.Local)
	
	// If we're past February 14 (from Feb 15 onwards), target next year
	if now.After(valentine) {
		valentine = time.Date(currentYear+1, 2, 14, 0, 0, 0, 0, time.Local)
	}
	
	return valentine
}

func handleCountdown(c *fiber.Ctx) error {
	now := time.Now()
	target := getTargetValentine()
	
	diff := target.Sub(now)
	
	// Check if it's Valentine's Day
	isValentine := now.Month() == 2 && now.Day() == 14
	
	totalSeconds := int64(diff.Seconds())
	if totalSeconds < 0 {
		totalSeconds = 0
	}
	
	days := int(diff.Hours()) / 24
	hours := int(diff.Hours()) % 24
	minutes := int(diff.Minutes()) % 60
	seconds := int(diff.Seconds()) % 60
	
	if days < 0 {
		days = 0
	}
	if hours < 0 {
		hours = 0
	}
	if minutes < 0 {
		minutes = 0
	}
	if seconds < 0 {
		seconds = 0
	}
	
	return c.JSON(CountdownInfo{
		TargetYear:     target.Year(),
		DaysLeft:       days,
		HoursLeft:      hours,
		MinutesLeft:    minutes,
		SecondsLeft:    seconds,
		TotalSeconds:   totalSeconds,
		IsValentineDay: isValentine,
	})
}

func handleDailyContent(c *fiber.Ctx) error {
	now := time.Now()
	dayOfYear := now.YearDay()
	
	// Use day of year to select content (deterministic for each day)
	quoteIndex := dayOfYear % len(quotes)
	japaneseIndex := dayOfYear % len(japaneseQuotes)
	factIndex := dayOfYear % len(facts)
	ideaIndex := dayOfYear % len(ideas)
	
	return c.JSON(DailyContent{
		Quote:     quotes[quoteIndex],
		Fact:      facts[factIndex],
		Idea:      ideas[ideaIndex],
		Japanese:  japaneseQuotes[japaneseIndex].Japanese,
		Romanji:   japaneseQuotes[japaneseIndex].Romanji,
		DayOfYear: dayOfYear,
	})
}
