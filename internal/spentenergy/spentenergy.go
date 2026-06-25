package spentenergy

import (
	"fmt"
	"log"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("steps must be greater than 0: %d", steps)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration must be positive")
	}
	if steps < 0 {
		log.Printf("Invalid steps value: %d. Steps must be greater than 0", steps)
		return 0, fmt.Errorf("steps cannot be negative: %d", steps)
	}
	if weight <= 0 {
		log.Printf("Invalid weight value: %.2f. Weight must be greater than 0", weight)
		return 0, fmt.Errorf("weight must be positive: %f", weight)
	}
	if height <= 0 {
		log.Printf("Invalid height value: %.2f. Height must be greater than 0", height)
		return 0, fmt.Errorf("height must be positive: %f", height)
	}
	if duration <= 0 {
		log.Printf("Invalid duration value: %v. Duration must be greater than 0", duration)
		return 0, fmt.Errorf("duration must be positive: %v", duration)
	}
	speed := MeanSpeed(steps, height, duration)
	baseCalories := (weight * speed * duration.Minutes()) / minInH
	calories := baseCalories * walkingCaloriesCoefficient
	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("steps must be greater than 0: %d", steps)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration must be positive")
	}
	if steps < 0 {
		log.Printf("Invalid steps value: %d. Steps must be greater than 0", steps)
		return 0, fmt.Errorf("steps cannot be negative: %d", steps)
	}
	if weight <= 0 {
		log.Printf("Invalid weight value: %.2f. Weight must be greater than 0", weight)
		return 0, fmt.Errorf("weight must be positive: %f", weight)
	}
	if height <= 0 {
		log.Printf("Invalid height value: %.2f. Height must be greater than 0", height)
		return 0, fmt.Errorf("height must be positive: %f", height)
	}
	if duration <= 0 {
		log.Printf("Invalid duration value: %v. Duration must be greater than 0", duration)
		return 0, fmt.Errorf("duration must be positive: %v", duration)
	}

	speed := MeanSpeed(steps, height, duration)
	durationMinutes := float64(duration / time.Minute)
	calories := (weight * speed * durationMinutes) / minInH
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 {
		return 0
	}

	if duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	durationHours := duration.Hours()
	return distance / durationHours
}

func Distance(steps int, height float64) float64 {
	stepLenght := height * stepLengthCoefficient
	totalDistanceMeters := float64(steps) * stepLenght
	return totalDistanceMeters / mInKm
}
