package main

import (
	"encoding/json"
	"fmt"
)

type Direction int

const (
	North Direction = iota
	East
	South
	West
)

type Month int

const (
	JANUARY Month = iota
	FEBRUARY
	MARCH
	APRIL
	MAY
	JUNE
	JULY
	AUGUST
	SEPTEMBER
	OCTOBER
	NOVEMBER
	DECEMBER
)

type Season int

const (
	SUMMER = iota
	WINTER
	AUTUMN
	SPRING
	RAINY
)

type PaymentMethod int

const (
	CreditCard PaymentMethod = iota + 1
	DebitCard
	BankTransfer
	PayPal
	Crypto
)

type ServerState int

const (
	StateIdle ServerState = iota
	StateConnected
	StateError
	StateRetrying
)

var stateName = map[ServerState]string{
	StateIdle:      "idle",
	StateConnected: "connected",
	StateError:     "error",
	StateRetrying:  "retrying",
}

func (ss ServerState) String() string {
	return stateName[ss]
}

func (d Direction) String() string {
	return [...]string{"North", "East", "South", "West"}[d]
}

func (m Month) String() string {
	return [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}[m]
}

func (s Season) String() string {
	return [...]string{"Summer", "winter", "Automn", "Spring", "Rainy"}[s]
}

// switch case with enums

// find season of given month

func findSeason(month Month) Season {
	var season Season
	switch month {

	case FEBRUARY, MARCH:
		season = SPRING

	case APRIL, MAY:
		season = SUMMER

	case NOVEMBER, DECEMBER, JANUARY:
		season = WINTER

	case JUNE, JULY, AUGUST, SEPTEMBER:
		season = RAINY

	case OCTOBER:
		season = AUTUMN

	default:
		season = -1 // Handle out-of-bounds cases gracefully
	}
	return season
}

func transition(s ServerState) ServerState {
	switch s {
	case StateIdle:
		return StateConnected
	case StateConnected, StateRetrying:
		return StateIdle
	case StateError:
		return StateError
	default:
		panic(fmt.Errorf("unknown state: %s", s))
	}
}

func (p PaymentMethod) String() string {
	return [...]string{"", "CreditCard", "DebitCard", "BankTransfer", "PayPal", "Crypto"}[p]
}

func (p PaymentMethod) IsValid() bool {
	return p >= CreditCard && p <= Crypto
}

// MarshalJSON custom JSON marshaling
func (p PaymentMethod) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.String())
}

func main() {
	var d Direction = East
	fmt.Println("Direction:", d) // Prints: Direction: East

	fmt.Println("Season of month:")

	var m Month = AUGUST
	fmt.Println("Month:", m)

	var s Season = findSeason(m)

	fmt.Println("Season:", s)

	fmt.Println("Server state:")

	ns := transition(StateIdle)
	fmt.Println(ns)
	ns2 := transition(ns)
	fmt.Println(ns2)

	// Valid payment
	paymentJSON := `{"amount": 99.99, "method": "PayPal", "details": "user@example.com"}`
	var payment Payment

	if err := json.Unmarshal([]byte(paymentJSON), &payment); err != nil {
		fmt.Println("Error:", err)
		return
	}

	if err := ProcessPayment(payment); err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Invalid payment
	invalidJSON := `{"amount": 199.99, "method": "Bitcoin", "details": "wallet_address"}`
	var invalidPayment Payment

	if err := json.Unmarshal([]byte(invalidJSON), &invalidPayment); err != nil {
		fmt.Println("Error:", err) // This will print: Error: invalid payment method: Bitcoin
	}

}

// UnmarshalJSON custom JSON unmarshaling
func (p *PaymentMethod) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	// Map string to enum value
	methodMap := map[string]PaymentMethod{
		"CreditCard":   CreditCard,
		"DebitCard":    DebitCard,
		"BankTransfer": BankTransfer,
		"PayPal":       PayPal,
		"Crypto":       Crypto,
	}

	if val, ok := methodMap[s]; ok {
		*p = val
		return nil
	}

	return fmt.Errorf("invalid payment method: %s", s)
}

type Payment struct {
	Amount  float64       `json:"amount"`
	Method  PaymentMethod `json:"method"`
	Details string        `json:"details"`
}

func ProcessPayment(p Payment) error {
	if !p.Method.IsValid() {
		return fmt.Errorf("invalid payment method: %v", p.Method)
	}

	fmt.Printf("Processing %s payment of $%.2f\n", p.Method, p.Amount)
	return nil
}
