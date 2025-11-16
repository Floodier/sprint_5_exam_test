package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"sprint_5_exam_test/internal/personaldata"
	"sprint_5_exam_test/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	info := strings.Split(datastring, ",")
	if len(info) != 2 {
		return errors.New("wrong data format. expecting: steps, time")
	}
	stepsInfo := info[0]
	steps, err := strconv.Atoi(stepsInfo)
	if err != nil {
		return err
	}
	if steps <= 0 {
		return fmt.Errorf("steps less or equal zero")
	}
	ds.Steps = steps

	durationInfo := info[1]
	duration, err := time.ParseDuration(durationInfo)
	if err != nil {
		return err
	}
	if duration <= 0 {
		return fmt.Errorf("duration less or equal zero")
	}
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	if distance <= 0 {
		return "", fmt.Errorf("error in distance length")
	}
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("error in walk calories calculation %w", err)
	}
	if calories <= 0 {
		return "", fmt.Errorf("error in calories quantity")
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
