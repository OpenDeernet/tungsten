// Package models holds the hotel's rows. Money is int64 cents, as the
// panel's Money fields store it. A stay is counted in nights: a guest who
// arrives on the 3rd and leaves on the 5th has the nights of the 3rd and
// the 4th.
package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
)

// User is a member of staff who signs in to the panel.
type User struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Password      string    `json:"-"`
	Role          string    `json:"role"`
	RememberToken *string   `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// User implements auth.Authenticatable for Laravel for Go's sign-in.
func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }

func (u User) AuthPassword() string { return u.Password }

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

// Staff roles. The director works in every house; the others in the houses
// they are put in (hotel_user).
const (
	Director     = "director"
	Manager      = "manager"
	Desk         = "desk"
	Housekeeping = "housekeeping"
)

func CurrentUser(ctx context.Context) *User { return auth.User[User](ctx) }

// Hotel is one house of the group.
type Hotel struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	Theme        string    `json:"theme"`   // its colours and photographs on the site
	Place        string    `json:"place"`   // "A harbour on the west coast"
	Night        string    `json:"night"`   // its line in the story of one night on the home page
	Tagline      string    `json:"tagline"` // the headline of its own page
	Intro        string    `json:"intro"`
	RoomsTitle   string    `json:"rooms_title"`
	DinnerTitle  string    `json:"dinner_title"`
	DinnerText   string    `json:"dinner_text"`
	MorningTitle string    `json:"morning_title"`
	Address      string    `json:"address"`
	Phone        string    `json:"phone"`
	Email        string    `json:"email"`
	CheckIn      string    `json:"check_in"`  // "15:00"
	CheckOut     string    `json:"check_out"` // "11:00"
	Position     int64     `json:"position"`
	Invoices     int64     `json:"-"` // the number of the last invoice
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Dish is a line of tonight's menu.
type Dish struct {
	ID        int64     `json:"id"`
	HotelID   int64     `json:"hotel_id"`
	Name      string    `json:"name"`
	Price     int64     `json:"price"`
	Position  int64     `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Way is how to get to a house, or something else to know before coming.
type Way struct {
	ID        int64     `json:"id"`
	HotelID   int64     `json:"hotel_id"`
	Title     string    `json:"title"`
	Text      string    `json:"text"`
	Position  int64     `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RoomType is what a guest books: "Harbour double". The rooms of a type
// are alike, so which one a guest gets is the hotel's choice.
type RoomType struct {
	ID          int64     `json:"id"`
	HotelID     int64     `json:"hotel_id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Summary     string    `json:"summary"`
	Description string    `json:"description"`
	Bed         string    `json:"bed"`
	View        string    `json:"view"`
	Size        int64     `json:"size"` // square metres
	Sleeps      int64     `json:"sleeps"`
	Price       int64     `json:"price"` // cents a night
	Position    int64     `json:"position"`
	Published   bool      `json:"published"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Amenity is something a room has: a bath, a balcony.
type Amenity struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Room is one door with a number on it.
type Room struct {
	ID         int64     `json:"id"`
	HotelID    int64     `json:"hotel_id"`
	RoomTypeID int64     `json:"room_type_id"`
	Number     string    `json:"number"`
	Floor      int64     `json:"floor"`
	InService  bool      `json:"in_service"` // off while it is being repaired
	State      string    `json:"state"`      // whether the next guest can have it
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Room states.
const (
	RoomReady   = "ready"
	RoomToClean = "to_clean"
)

// Guest is a person who has booked at the hotel.
type Guest struct {
	ID        int64     `json:"id"`
	HotelID   int64     `json:"hotel_id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     *string   `json:"phone"`
	Country   *string   `json:"country"`
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Reservation statuses.
const (
	Confirmed = "confirmed"
	InHouse   = "in_house"
	Departed  = "departed"
	Cancelled = "cancelled"
	NoShow    = "no_show"
)

// Where a reservation came from.
const (
	FromSite  = "site"
	FromPhone = "phone"
	FromDesk  = "desk"
)

// Reservation is one room for one stay. Its nights are rows of their own
// (RoomNight): the booking package writes both, and nothing else may.
type Reservation struct {
	ID          int64      `json:"id"`
	HotelID     int64      `json:"hotel_id"`
	GuestID     int64      `json:"guest_id"`
	RoomTypeID  int64      `json:"room_type_id"`
	RoomID      int64      `json:"room_id"`
	Reference   string     `json:"reference"` // "SV-7K2M9Q", what the guest quotes
	Token       string     `json:"-"`         // opens the guest's own page
	Arrival     date.Date  `json:"arrival"`
	Departure   date.Date  `json:"departure"`
	Nights      int64      `json:"nights"`
	Guests      int64      `json:"guests"`
	Status      string     `json:"status"`
	Source      string     `json:"source"`
	RatePlanID  int64      `json:"rate_plan_id"`
	OfferID     *int64     `json:"offer_id"`
	RoomTotal   int64      `json:"room_total"`   // cents, all nights
	Discount    int64      `json:"discount"`     // cents, off the room
	ExtrasTotal int64      `json:"extras_total"` // cents
	Total       int64      `json:"total"`        // cents, what the guest pays
	Paid        int64      `json:"paid"`         // cents, refunds taken off; the sum of its payments
	Note        *string    `json:"note"`
	CancelledAt *time.Time `json:"cancelled_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Season moves the price of the nights in it, the last one included.
type Season struct {
	ID         int64     `json:"id"`
	HotelID    int64     `json:"hotel_id"`
	Name       string    `json:"name"`
	FirstNight date.Date `json:"first_night"`
	LastNight  date.Date `json:"last_night"`
	Percent    int64     `json:"percent"`    // +30 is dearer, -15 is cheaper
	MinNights  int64     `json:"min_nights"` // for a stay that begins in it
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// RatePlan is a way to buy a room: flexible, or cheaper and final.
type RatePlan struct {
	ID         int64     `json:"id"`
	HotelID    int64     `json:"hotel_id"`
	Name       string    `json:"name"`
	Summary    string    `json:"summary"`
	Percent    int64     `json:"percent"`
	Refundable bool      `json:"refundable"`
	Position   int64     `json:"position"`
	Published  bool      `json:"published"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Offer is a code that takes a part off the room.
type Offer struct {
	ID        int64     `json:"id"`
	HotelID   int64     `json:"hotel_id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"` // in capitals
	Percent   int64     `json:"percent"`
	MinNights int64     `json:"min_nights"`
	FirstDay  date.Date `json:"first_day"` // when it can be used to book
	LastDay   date.Date `json:"last_day"`
	MaxUses   *int64    `json:"max_uses"`
	Uses      int64     `json:"uses"` // kept by the booking package
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// What an extra's price is for.
const (
	PerStay       = "stay"
	PerNight      = "night"
	PerGuest      = "guest"
	PerGuestNight = "guest_night"
)

// Extra is something to add to a stay: breakfast, the boat to the rocks.
type Extra struct {
	ID        int64     `json:"id"`
	HotelID   int64     `json:"hotel_id"`
	Name      string    `json:"name"`
	Summary   string    `json:"summary"`
	Price     int64     `json:"price"` // cents
	Per       string    `json:"per"`
	Position  int64     `json:"position"`
	Published bool      `json:"published"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ReservationExtra is an extra on a stay, at the price it was sold at.
type ReservationExtra struct {
	ID            int64     `json:"id"`
	HotelID       int64     `json:"hotel_id"`
	ReservationID int64     `json:"reservation_id"`
	ExtraID       int64     `json:"extra_id"`
	Name          string    `json:"name"`
	Quantity      int64     `json:"quantity"`
	Price         int64     `json:"price"`
	Total         int64     `json:"total"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Ways to pay.
const (
	ByCard     = "card"
	ByCash     = "cash"
	ByTransfer = "transfer"
)

// Payment is money a guest gave, or got back when Amount is below zero.
type Payment struct {
	ID            int64     `json:"id"`
	HotelID       int64     `json:"hotel_id"`
	ReservationID int64     `json:"reservation_id"`
	UserID        int64     `json:"user_id"` // who took it
	Amount        int64     `json:"amount"`
	Method        string    `json:"method"`
	Reference     string    `json:"reference"` // the terminal's number, or why it was given back
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Invoice is a stay's bill. Each house numbers its own, without a gap.
type Invoice struct {
	ID            int64     `json:"id"`
	HotelID       int64     `json:"hotel_id"`
	ReservationID int64     `json:"reservation_id"`
	Number        int64     `json:"number"`
	Day           date.Date `json:"day"`
	Total         int64     `json:"total"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Cleaning kinds and states.
const (
	AfterGuest = "after_guest" // all of it, for the next one
	DuringStay = "during_stay" // a tidy, for the one who is there

	CleaningToDo     = "to_do"
	CleaningUnderWay = "under_way"
	CleaningDone     = "done"
)

// Cleaning is a room housekeeping has to do, or has done.
type Cleaning struct {
	ID         int64      `json:"id"`
	HotelID    int64      `json:"hotel_id"`
	RoomID     int64      `json:"room_id"`
	UserID     *int64     `json:"user_id"`
	Day        date.Date  `json:"day"`
	Kind       string     `json:"kind"`
	State      string     `json:"state"`
	Urgent     bool       `json:"urgent"` // somebody arrives in it today
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// Fault states.
const (
	FaultOpen  = "open"
	FaultFixed = "fixed"
)

// Fault is something broken, in a room or elsewhere in the house.
type Fault struct {
	ID        int64      `json:"id"`
	HotelID   int64      `json:"hotel_id"`
	RoomID    *int64     `json:"room_id"`
	UserID    int64      `json:"user_id"` // who saw it
	Title     string     `json:"title"`
	Detail    *string    `json:"detail"`
	Blocks    bool       `json:"blocks"` // nobody can sleep there until it is repaired
	State     string     `json:"state"`
	FixedAt   *time.Time `json:"fixed_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// RoomNight is one room sold for one night. The table has at most one row
// for a room and a night, which is what keeps a room from being sold twice.
type RoomNight struct {
	ID            int64     `json:"id"`
	HotelID       int64     `json:"hotel_id"`
	RoomID        int64     `json:"room_id"`
	RoomTypeID    int64     `json:"room_type_id"`
	ReservationID int64     `json:"reservation_id"`
	Night         date.Date `json:"night"`
	Price         int64     `json:"price"`
}

// Review states. A review is read by the house before the site shows it.
const (
	ReviewWaiting   = "waiting"
	ReviewPublished = "published"
	ReviewHidden    = "hidden"
)

// Review is what a guest wrote after a stay, one for each stay.
type Review struct {
	ID            int64      `json:"id"`
	HotelID       int64      `json:"hotel_id"`
	ReservationID int64      `json:"reservation_id"`
	Signed        string     `json:"signed"` // the name it is shown under
	Rating        int64      `json:"rating"` // 1 to 5
	Title         string     `json:"title"`
	Text          string     `json:"text"`
	State         string     `json:"state"`
	Reply         *string    `json:"reply"` // the house's answer, shown under it
	RepliedAt     *time.Time `json:"replied_at"`
	PublishedAt   *time.Time `json:"published_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// Inquiry states.
const (
	InquiryNew      = "new"
	InquiryAnswered = "answered"
)

// Inquiry is a question sent from a house's page.
type Inquiry struct {
	ID         int64      `json:"id"`
	HotelID    int64      `json:"hotel_id"`
	Name       string     `json:"name"`
	Email      string     `json:"email"`
	Dates      *string    `json:"dates"` // as they wrote them
	Message    string     `json:"message"`
	State      string     `json:"state"`
	Answer     *string    `json:"answer"`  // what the house told them
	UserID     *int64     `json:"user_id"` // who answered
	AnsweredAt *time.Time `json:"answered_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
