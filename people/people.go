package people

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// PageSize is the number of records returned per page.
const PageSize = 100

// Total is the number of generated records.
const Total = 1000

type Person struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Age         int    `json:"age"`
	Gender      string `json:"gender"`
	DateOfBirth string `json:"dateOfBirth"`
	Birthplace  string `json:"birthplace"`
}

var firstNamesMale = []string{
	"James", "John", "Robert", "Michael", "William", "David", "Richard", "Joseph",
	"Thomas", "Charles", "Daniel", "Matthew", "Anthony", "Mark", "Paul", "Steven",
	"Andrew", "Kevin", "Brian", "George", "Edward", "Ronald", "Timothy", "Jason",
	"Jeffrey", "Ryan", "Jacob", "Gary", "Nicholas", "Eric",
}

var firstNamesFemale = []string{
	"Mary", "Patricia", "Jennifer", "Linda", "Elizabeth", "Barbara", "Susan",
	"Jessica", "Sarah", "Karen", "Nancy", "Lisa", "Margaret", "Betty", "Sandra",
	"Ashley", "Kimberly", "Emily", "Donna", "Michelle", "Carol", "Amanda",
	"Melissa", "Deborah", "Stephanie", "Rebecca", "Laura", "Sharon", "Cynthia", "Amy",
}

var lastNames = []string{
	"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis",
	"Rodriguez", "Martinez", "Hernandez", "Lopez", "Gonzalez", "Wilson", "Anderson",
	"Thomas", "Taylor", "Moore", "Jackson", "Martin", "Lee", "Perez", "Thompson",
	"White", "Harris", "Sanchez", "Clark", "Ramirez", "Lewis", "Robinson",
}

var cities = []string{
	"Auckland, New Zealand", "Wellington, New Zealand", "Christchurch, New Zealand",
	"Sydney, Australia", "Melbourne, Australia", "London, England", "Manchester, England",
	"New York, USA", "Los Angeles, USA", "Chicago, USA", "Toronto, Canada",
	"Vancouver, Canada", "Dublin, Ireland", "Edinburgh, Scotland", "Paris, France",
	"Berlin, Germany", "Amsterdam, Netherlands", "Tokyo, Japan", "Singapore, Singapore",
	"Cape Town, South Africa",
}

var genders = []string{"Male", "Female"}

// All holds the generated dataset, created once at package init.
var All = generate(Total)

// mu guards writes to All (e.g. from Add) since the dev server can handle
// concurrent requests.
var mu sync.Mutex

// Add appends a new person to All, assigning it the next sequential ID.
func Add(p Person) Person {
	mu.Lock()
	defer mu.Unlock()
	p.ID = len(All) + 1
	All = append(All, p)
	return p
}

func generate(n int) []Person {
	rng := rand.New(rand.NewSource(42))
	now := time.Now()

	list := make([]Person, 0, n)
	for i := 1; i <= n; i++ {
		gender := genders[rng.Intn(len(genders))]

		var first string
		if gender == "Male" {
			first = firstNamesMale[rng.Intn(len(firstNamesMale))]
		} else {
			first = firstNamesFemale[rng.Intn(len(firstNamesFemale))]
		}
		last := lastNames[rng.Intn(len(lastNames))]

		age := 18 + rng.Intn(73) // 18-90 inclusive
		dob := now.AddDate(-age, -rng.Intn(12), -rng.Intn(28))

		list = append(list, Person{
			ID:          i,
			Name:        fmt.Sprintf("%s %s", first, last),
			Age:         age,
			Gender:      gender,
			DateOfBirth: dob.Format("2006-01-02"),
			Birthplace:  cities[rng.Intn(len(cities))],
		})
	}
	return list
}

// Page returns the records for the given 1-indexed page, along with the
// total record count and total number of pages.
func Page(page, pageSize int) (items []Person, total int, totalPages int) {
	total = len(All)
	if pageSize <= 0 {
		pageSize = PageSize
	}
	totalPages = (total + pageSize - 1) / pageSize

	if page < 1 {
		page = 1
	}

	start := (page - 1) * pageSize
	if start >= total {
		return []Person{}, total, totalPages
	}

	end := start + pageSize
	if end > total {
		end = total
	}

	return All[start:end], total, totalPages
}
