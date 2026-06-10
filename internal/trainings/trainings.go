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
	list := strings.Split(datastring, ",")
	if len(list) != 3 {
		return errors.New("incorrect string format")
	}
	steps, err := strconv.Atoi(list[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("incorrect steps")
	}

	t.Steps = steps
	t.TrainingType = list[1]
	duration, err := time.ParseDuration(list[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("incorrect duration")
	}
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanspeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var cal float64
	var err error
	if t.TrainingType == "Бег" {
		cal, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	} else if t.TrainingType == "Ходьба" {
		cal, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	} else {
		return "", errors.New("unknown type of training")
	}
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		meanspeed,
		cal,
	)
	return result, nil
}
