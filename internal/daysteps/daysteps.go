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

// Parse парсит строку формата "678,0h50m"
func (ds *DaySteps) Parse(datastring string) (err error) {
	funcData := strings.Split(datastring, ",")
	if len(funcData) != 2 {
		return errors.New("wrong data")
	}

	ds.Steps, err = strconv.Atoi(funcData[0])
	if err != nil {
		return err
	}

	if ds.Steps <= 0 {
		return errors.New("zero steps")
	}

	ds.Duration, err = time.ParseDuration(funcData[1])
	if err != nil {
		return err
	}

	if ds.Duration <= 0 {
		return errors.New("zero duration")
	}

	return nil
}

// ActionInfo возвращает информацию о количестве шагов, пройденном расстоянии и количестве потраченных калорий
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	actionInfo := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories,
	)
	return actionInfo, nil
}
