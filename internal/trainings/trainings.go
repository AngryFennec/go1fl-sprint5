package trainings

import (
	"errors"
	"fmt"
	"log"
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

// Parse парсит строку вида "3456,Ходьба,3h00m"
func (t *Training) Parse(datastring string) (err error) {
	funcData := strings.Split(datastring, ",")
	if len(funcData) != 3 {
		return errors.New("wrong data")
	}

	t.Steps, err = strconv.Atoi(funcData[0])
	if err != nil {
		return err
	}

	if t.Steps <= 0 {
		return errors.New("zero steps")
	}

	t.TrainingType = funcData[1]

	t.Duration, err = time.ParseDuration(funcData[2])
	if err != nil {
		return err
	}
	if t.Duration <= 0 {
		return errors.New("zero duration")
	}

	return nil

}

// ActionInfo возвращает строку с данными о тренировке
func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var calories float64
	var err error
	switch t.TrainingType {
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		err := errors.New("неизвестный тип тренировки")
		log.Println(err)
		return "", err
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, speed, calories), nil
}
