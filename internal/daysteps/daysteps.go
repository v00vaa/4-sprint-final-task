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
)

var (
	errInvalidElementCount = errors.New("invalid number of elements")
	errInvalidSteps        = errors.New("steps count must be greater than 0")
	errInvalidDuration     = errors.New("duration must be greater than 0")
)

func parsePackage(data string) (int, time.Duration, error) {
	inf := strings.Split(data, ",")
	if len(inf) != 2 {
		return 0, 0, errInvalidElementCount
	}
	step, err := strconv.Atoi(inf[0])
	if err != nil {
		return 0, 0, err
	}
	if step <= 0 {
		return 0, 0, errInvalidSteps
	}
	t, err := time.ParseDuration(inf[1])
	if err != nil {
		return 0, 0, err
	}
	if t <= 0 {
		return 0, 0, errInvalidDuration
	}
	return step, t, nil
}

func DayActionInfo(data string, weight, height float64) string {
	step, t, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if step <= 0 {
		return ""
	}
	distance := stepLength * float64(step) / mInKm
	ccal, err := spentcalories.WalkingSpentCalories(step, weight, height, t)
	if err != nil {
		log.Println(err)
		return ""
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %0.2f км.\nВы сожгли %0.2f ккал.\n", step, distance, ccal)
	return result
}
