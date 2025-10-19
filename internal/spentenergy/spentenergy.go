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
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("Некорректные данные")
	}
	speed := MeanSpeed(steps, height, duration)
	min := duration.Minutes()
	fmt.Printf("DEBUG: weight=%.2f, meanSpeed=%.2f, durationMinutes=%.2f\n", weight, speed, duration.Minutes())
	cal := (weight * speed * min) / float64(minInH)
	walkCal := cal * walkingCaloriesCoefficient
	return walkCal, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("Некорректные данные")
	}
	speed := MeanSpeed(steps, height, duration)
	min := duration.Minutes()
	fmt.Printf("DEBUG: weight=%.2f, meanSpeed=%.2f, durationMinutes=%.2f\n", weight, speed, duration.Minutes())
	runCal := (weight * speed * min) / float64(minInH)
	return runCal, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	if duration.Hours() == 0 {
		return 0
	}
	return (distance / duration.Hours())
}

func Distance(steps int, height float64) float64 {
	if steps <= 0 || height <= 0 {
		return 0
	}
	step_length := height * stepLengthCoefficient
	length := (step_length * float64(steps)) / mInKm
	return length
}
