package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	slices := strings.Split(datastring, ",")
	if len(slices) != 3 {
		return errors.New("incorrect datastring format")
	}
	steps, err := strconv.Atoi(slices[0])
	if err != nil {
		return errors.New("incorrect steps data")
	}
	if steps <= 0 {
		return errors.New("incorrect steps amount")
	}
	t.Steps = steps
	t.TrainingType = slices[1]
	duration, err := time.ParseDuration(slices[2])
	if err != nil {
		return errors.New("incorrect duration data")
	}
	if duration <= 0 {
		return errors.New("incorrect duration")
	}
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	switch t.TrainingType {
	case "Бег":
		{
			calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories), nil
		}
	case "Ходьба":
		{
			calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories), nil
		}
	default:
		{
			return "", errors.New("неизвестный тип тренировки")
		}

	}
}
