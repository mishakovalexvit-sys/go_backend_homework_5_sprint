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
	if datastring == "" {
		return errors.New("have not datastring")
	}
	strs := strings.Split(datastring, ",")
	if len(strs) != 3 {
		return errors.New("len(strs) != 3")
	}
	t.Steps, err = strconv.Atoi(strs[0])
	if err != nil {
		return err
	}
	if t.Steps <= 0 {
		return errors.New("t.Steps <= 0")
	}
	t.TrainingType = strs[1]
	t.Duration, err = time.ParseDuration(strs[2])
	if err != nil {
		return err
	}
	if t.Duration <= 0 {
		return errors.New("t.Duration <= 0")
	}
	return nil
}

func (t Training) ActionInfo() (string, error) {
	dist := spentenergy.Distance(t.Steps, t.Personal.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	var calories float64
	var err error
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("error in func RunningSpentCalories: %w", err)
		}
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("error in func WalkingSpentCalories: %w", err)
		}
	default:
		return "", errors.New("have not TrainingType")
	}
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %0.2f ч.\nДистанция: %0.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, speed, calories)
	return result, nil
}
