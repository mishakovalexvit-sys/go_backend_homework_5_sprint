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
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	strs := strings.Split(datastring, ",")
	if len(strs) != 2 {
		return errors.New("len(strs) != 2")
	}
	ds.Steps, err = strconv.Atoi(strs[0])
	if err != nil {
		return err
	}
	if ds.Steps <= 0 {
		return errors.New("ds.Steps <= 0")
	}

	ds.Duration, err = time.ParseDuration(strs[1])
	if err != nil {
		return err
	}
	if ds.Duration <= 0 {
		return errors.New("ds.Duration <= 0")
	}
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	dist := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calories)
	return result, nil
}
