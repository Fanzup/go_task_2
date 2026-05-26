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
	sliceStr := strings.Split(datastring, ",")
	if len(sliceStr) != 2 {
		return errors.New("incorrect string: arguments is not equal 2")
	}

	ds.Steps, err = strconv.Atoi(sliceStr[0])

	if err != nil {
		return err
	}

	if ds.Steps <= 0 {
		return errors.New("incorrect value steps")
	}

	ds.Duration, err = time.ParseDuration(sliceStr[1])
	if err != nil {
		return err
	}

	if ds.Duration <= 0 {
		return errors.New("incorrect duration")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %v.\nДистанция составила %0.2f км.\nВы сожгли %0.2f ккал.\n", ds.Steps, distance, calories), nil
}
