package spentenergy

import (
	"fmt"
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
	switch {
	case weight <= 0:
		return 0, fmt.Errorf("weight must be positive")

	case height <= 0:
		return 0, fmt.Errorf("height must be positive")

	case steps <= 0:
		return 0, fmt.Errorf("steps must be positive")

	case duration <= 0:
		return 0, fmt.Errorf("duration must be positive")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	calories := ((weight * meanSpeed * duration.Minutes()) / minInH) * walkingCaloriesCoefficient
	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	switch {
	case weight <= 0:
		return 0, fmt.Errorf("weight must be positive")

	case height <= 0:
		return 0, fmt.Errorf("height must be positive")

	case steps <= 0:
		return 0, fmt.Errorf("steps must be positive")

	case duration <= 0:
		return 0, fmt.Errorf("duration must be positive")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	calories := (duration.Minutes() * weight * meanSpeed) / minInH
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	distance := Distance(steps, height)
	hours := duration.Hours()
	if hours <= 0 {
		return 0
	}
	avgSpeed := distance / hours
	return avgSpeed
}

func Distance(steps int, height float64) float64 {
	if steps <= 0 {
		return 0
	}
	if height <= 0 {
		return 0
	}
	stepLength := height * stepLengthCoefficient
	distance := float64(steps) * stepLength / mInKm
	return distance
}
