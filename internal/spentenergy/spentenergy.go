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
	if steps <= 0 {
		return 0, fmt.Errorf("steps %d are less or equal zero", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weight %.2f is less or equal zero", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("height %.2f is less or equal zero", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration %v is less or equal zero", duration)
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	wsc := (weight * meanSpeed * float64(duration.Minutes())) / minInH * walkingCaloriesCoefficient
	return wsc, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("steps %d are less or equal zero", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weight %2f is less or equal zero", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("height %2f is less or equal zero", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration %v is less or equal zero", duration)
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	rsc := (weight * meanSpeed * float64(duration.Minutes())) / minInH
	return rsc, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	meanSpeed := distance / duration.Hours()
	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	distance := (float64(steps) * height * stepLengthCoefficient) / mInKm
	return distance
}
