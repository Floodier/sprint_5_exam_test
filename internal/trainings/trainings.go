package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"sprint_5_exam_test/internal/personaldata"
	"sprint_5_exam_test/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	pData := strings.Split(datastring, ",")
	if len(pData) != 3 {
		return fmt.Errorf("data is unexpectable. expecting: steps, training type, duration")
	}
	steps, err := strconv.Atoi(pData[0])
	if err != nil {
		return fmt.Errorf("steps data errorr: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("steps are less or equal zero")
	}
	t.Steps = steps

	trType := pData[1]
	if len(trType) == 0 {
		return fmt.Errorf("error in activity type")
	}
	t.TrainingType = trType

	trHours, err := time.ParseDuration(pData[2])
	if err != nil {
		return fmt.Errorf("duration data errorr: %w", err)
	}
	if trHours <= 0 {
		return fmt.Errorf("time is less or equal zero")
	}
	t.Duration = trHours
	return nil
}

func (t Training) ActionInfo() (string, error) {
	tType := t.TrainingType
	distance := spentenergy.Distance(t.Steps, t.Height)
	if distance <= 0 {
		return "", fmt.Errorf("distance is less or equal 0")
	}
	mean := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if mean <= 0 {
		return "", fmt.Errorf("meanspeed is les or equal 0")
	}
	run, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	if err != nil {
		return "", fmt.Errorf("error in run data")
	}
	walk, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	if err != nil {
		return "", fmt.Errorf("error in walk data")
	}
	switch tType {
	case "Бег":

		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			tType, t.Duration.Hours(), distance, mean, run), nil

	case "Ходьба":

		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			tType, t.Duration.Hours(), distance, mean, walk), nil

	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)

	}
}
