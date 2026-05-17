package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

var (
	errInvalidElementCount = errors.New("invalid number of elements")
	errInvalidSteps        = errors.New("steps count must be greater than 0")
	errInvalidWeight       = errors.New("weight must be greater than 0")
	errInvalidHeight       = errors.New("height must be greater than 0")
	errInvalidDuration     = errors.New("duration must be greater than 0")
	errUndefType           = errors.New("неизвестный тип тренировки")
)

func parseTraining(data string) (int, string, time.Duration, error) {
	inf := strings.Split(data, ",")
	if len(inf) != 3 {
		return 0, "", 0, errInvalidElementCount
	}
	step, err := strconv.Atoi(inf[0])
	if err != nil {
		return 0, "", 0, err
	}
	if step <= 0 {
		return 0, "", 0, errInvalidSteps
	}
	t, err := time.ParseDuration(inf[2])
	if err != nil {
		return 0, "", 0, err
	}
	if t <= 0 {
		return 0, "", 0, errInvalidDuration
	}
	return step, inf[1], t, nil
}

func distance(steps int, height float64) float64 {
	return height * stepLengthCoefficient * float64(steps) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distance := distance(steps, height)
	return distance / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	step, training, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	distance := distance(step, height)
	meanSpeed := meanSpeed(step, height, duration)
	var ccal float64
	switch training {
	case "Бег":
		ccal, err = RunningSpentCalories(step, weight, height, duration)
	case "Ходьба":
		ccal, err = WalkingSpentCalories(step, weight, height, duration)
	default:
		return "", errUndefType
	}
	if err != nil {
		log.Println(err)
		return "", err
	}
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %0.2f ч.\nДистанция: %0.2f км.\nСкорость: %0.2f км/ч\nСожгли калорий: %0.2f\n",
		training, duration.Hours(), distance, meanSpeed, ccal)
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errInvalidSteps
	}

	if weight <= 0 {
		return 0, errInvalidWeight
	}

	if height <= 0 {
		return 0, errInvalidHeight
	}

	if duration <= 0 {
		return 0, errInvalidDuration
	}
	meanSpeed := meanSpeed(steps, height, duration)
	minute := duration.Minutes()
	return (weight * meanSpeed * minute) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errInvalidSteps
	}

	if weight <= 0 {
		return 0, errInvalidWeight
	}

	if height <= 0 {
		return 0, errInvalidHeight
	}

	if duration <= 0 {
		return 0, errInvalidDuration
	}
	meanSpeed := meanSpeed(steps, height, duration)
	minute := duration.Minutes()
	return (weight * meanSpeed * minute) / minInH * walkingCaloriesCoefficient, nil
}
