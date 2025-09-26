package spentenergy

import (
	"errors"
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

// WalkingSpentCalories вычисляет потраченные калории при ходьбе
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := RunningSpentCalories(steps, weight, height, duration)

	if err != nil {
		return 0, err
	}

	spentCalories := calories * walkingCaloriesCoefficient
	return spentCalories, nil
}

// RunningSpentCalories вычисляет потраченные калории при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("zero steps")
	}
	if duration <= 0 {
		return 0, errors.New("zero duration")
	}
	if weight <= 0 {
		return 0, errors.New("zero weight")
	}
	if height <= 0 {
		return 0, errors.New("zero height")
	}

	speed := MeanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()
	calories := (weight * speed * durationInMinutes) / float64(minInH)

	return calories, nil
}

// MeanSpeed вычисляет среднюю скорость в километрах в час
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 {
		log.Println("wrong steps number")
		return 0
	}
	if duration <= 0 {
		log.Println("wrong duration")
		return 0
	}
	distance := Distance(steps, height)
	speed := distance / duration.Hours()
	return speed
}

// Distance вычисляет пройденное расстояние в километрах
func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return stepLength * float64(steps) / mInKm
}
