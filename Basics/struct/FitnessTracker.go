package main

import (
	"fmt"
	"time"
)

// TODO: Define the `Workout` interface here
type Workout interface {
	Duration() time.Duration
	CaloriesBurned() float64
	RecordStats()
	GetType() string
}

// TODO: Add method signatures here
/*
func (w Workout) Duration () time.Duration{
  return w.duration
}
*/

// CardioWorkout struct
type CardioWorkout struct {
	duration     time.Duration
	distance     float64
	avgHeartRate float64
}

// TODO: Implement other CardioWorkout methods
func (c CardioWorkout) Duration() time.Duration {
	return c.duration
}

func (w CardioWorkout) CaloriesBurned() float64 {
	calories := w.duration.Minutes() * 10 * (w.avgHeartRate / 100)
	return calories
}

func (c CardioWorkout) RecordStats() {
	fmt.Printf("Duration: %v\n", c.duration)
	fmt.Printf("Distance: %.2f\n", c.distance)
	fmt.Printf("Avg Heart Rate: %.2f\n", c.avgHeartRate)
}

func (w CardioWorkout) GetType() string {
	return "Cardio"
}

// StrengthWorkout struct
type StrengthWorkout struct {
	duration time.Duration
	weight   int
	reps     int
	sets     int
}

func (s StrengthWorkout) Duration() time.Duration {
	return s.duration
}

// TODO: Implement other StrengthWorkout methods

func (w StrengthWorkout) CaloriesBurned() float64 {
	var calories float64
	calories = w.duration.Minutes() * 5 * (float64(w.weight) / 10)
	return calories
}

func (w StrengthWorkout) RecordStats() {
	fmt.Printf("Duration: %v\n", w.duration)
	fmt.Printf("Weight: %v\n", w.weight)
	fmt.Printf("reps: %v\n", w.reps)
	fmt.Printf("sets: %v\n", w.sets)
}

func (w StrengthWorkout) GetType() string {
	return "Strength"
}

func summarizeWorkouts(workouts []Workout) {
	for _, w := range workouts {
		w.RecordStats()
	}
}

func main() {
	// TODO: Create workout slice and add workouts
	workouts := []Workout{
		CardioWorkout{
			duration:     1,
			distance:     15,
			avgHeartRate: 120,
		},
		StrengthWorkout{
			duration: 1,
			weight:   20,
			reps:     2,
			sets:     5,
		},
	}

	fmt.Println("Workout Summary:")

	// TODO: Call summarizeWorkouts function
	summarizeWorkouts(workouts)
}
