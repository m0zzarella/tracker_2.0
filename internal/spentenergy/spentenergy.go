package spentenergy

import (
	"errors"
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
		return 0, errors.New("incorrect steps")
	}
	if weight <= 0 {
		return 0, errors.New("incorrect weight")
	}
	if height <= 0 {
		return 0, errors.New("incorrect height")
	}
	if duration <= 0 {
		return 0, errors.New("incorrect duration")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	t := duration.Minutes()
	cal := (weight * meanSpeed * t) / minInH
	result := cal * walkingCaloriesCoefficient
	return result, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("incorrect steps")
	}
	if weight <= 0 {
		return 0, errors.New("incorrect weight")
	}
	if height <= 0 {
		return 0, errors.New("incorrect height")
	}
	if duration <= 0 {
		return 0, errors.New("incorrect duration")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	t := duration.Minutes()
	cal := (weight * meanSpeed * t) / minInH
	return cal, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	d := Distance(steps, height)
	h := duration.Hours()
	return d / h
}

func Distance(steps int, height float64) float64 {
	distance := (height * stepLengthCoefficient) * float64(steps)
	return distance / float64(mInKm)
}
