package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	strs := strings.Split(datastring, ",")
	if len(strs) != 2 {
		return errors.New("wrong datastring input")
	}
	ds.Steps, err = strconv.Atoi(strs[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w", err)
	}
	if ds.Steps <= 0 {
		return errors.New("Steps must be > 0")
	}

	ds.Duration, err = time.ParseDuration(strs[1])
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}
	if ds.Duration <= 0 {
		return errors.New("Duration must be > 0")
	}
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("error in func WalkingSpentCalories: %w", err)
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calories)
	return result, nil
}
