package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
	// Формат времени
	layout = "03h04m"
)

func parsePackage(data string) (int, time.Duration, error) {

	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, time.Duration(0), errors.New("неверный формат данных") // текст ошибки?
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, time.Duration(0), err
	}
	if steps <= 0 {
		return 0, time.Duration(0), errors.New("некорректное количество шагов") // текст ошибки?
	}

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, time.Duration(0), err
	}
	if duration <= time.Duration(0) {
		return 0, time.Duration(0), errors.New("некорректная продолжительность") // текст ошибки?
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {

	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		return ""
	}

	distance := float64(steps) * stepLength / mInKm
	if distance <= 0.0 {
		return ""
	}
	cal, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if cal <= 0.0 {
		return ""
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, cal)

	return result
}
