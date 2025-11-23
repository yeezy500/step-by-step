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

func parseTraining(data string) (int, string, time.Duration, error) {

	parts := strings.Split(data, ",")

	if len(parts) != 3 {
		return 0, "", time.Duration(0), errors.New("некорректный формат данных")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", time.Duration(0), err
	}
	if steps <= 0.0 {
		return 0, "", time.Duration(0), errors.New("некорректное количество шагов")
	}

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", time.Duration(0), err
	}
	if duration <= time.Duration(0) {
		return 0, "", time.Duration(0), errors.New("некорректная продолжительность")
	}

	return steps, parts[1], duration, nil

}

func distance(steps int, height float64) float64 {

	stepL := height * stepLengthCoefficient

	return float64(steps) * stepL / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration <= time.Duration(0) {
		return 0.0
	}

	dist := distance(steps, height)

	return dist / duration.Hours()

}

func TrainingInfo(data string, weight, height float64) (string, error) {

	steps, trainingT, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	switch trainingT {
	case "Бег":
		distance := distance(steps, height)
		mSpeed := meanSpeed(steps, height, duration)
		cal, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", trainingT, duration.Hours(), distance, mSpeed, cal)
		return result, nil

	case "Ходьба":
		distance := distance(steps, height)
		mSpeed := meanSpeed(steps, height, duration)
		cal, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", trainingT, duration.Hours(), distance, mSpeed, cal)
		return result, nil

	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0.0, errors.New("количество шагов меньше 1")
	}
	if weight <= 0 {
		return 0.0, errors.New("вес меньше 1")
	}
	if height <= 0 {
		return 0.0, errors.New("рост меньше 1")
	}
	if duration <= time.Duration(0) {
		return 0.0, errors.New("продолжительность < 1")
	}

	mSpeed := meanSpeed(steps, height, duration)
	cal := (weight * mSpeed * duration.Minutes()) / minInH

	return cal, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0.0, errors.New("количество шагов меньше 1")
	}
	if weight <= 0 {
		return 0.0, errors.New("вес меньше 1")
	}
	if height <= 0 {
		return 0.0, errors.New("рост меньше 1")
	}
	if duration <= time.Duration(0) {
		return 0.0, errors.New("продолжительность < 1")
	}

	mSpeed := meanSpeed(steps, height, duration)
	cal := (weight * mSpeed * duration.Minutes()) / minInH

	return cal * walkingCaloriesCoefficient, nil

}
