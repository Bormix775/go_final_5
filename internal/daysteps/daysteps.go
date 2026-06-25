package daysteps

import (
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
	if datastring == "" {
		err = fmt.Errorf("invalid format: empty input")
		return
	}

	parts := strings.Split(datastring, ",")

	if len(parts) != 2 {
		err = fmt.Errorf("invalid format: expected 2 parts separated by commas")
		return
	}

	stepsStr := strings.TrimSpace(parts[0])
	durationStr := strings.TrimSpace(parts[1])

	if stepsStr != parts[0] {
		err = fmt.Errorf("invalid format: steps contain spaces")
		return
	}

	if durationStr != parts[1] {
		err = fmt.Errorf("invalid format: duration contains spaces")
		return
	}

	steps, e := strconv.Atoi(stepsStr)
	if e != nil {
		err = fmt.Errorf("failed to parse steps: %w", e)
		return
	}

	if steps <= 0 {
		err = fmt.Errorf("steps must be greater than 0: %d", steps)
		return
	}
	ds.Steps = steps

	duration, e := time.ParseDuration(durationStr)
	if e != nil {
		err = fmt.Errorf("failed to parse duration: %w", e)
		return
	}

	if duration <= 0 {
		err = fmt.Errorf("duration must be positive: %v", duration)
		return
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 {
		return "", fmt.Errorf("steps must be greater than 0: %d", ds.Steps)
	}

	if ds.Duration <= 0 {
		return "", fmt.Errorf("duration must be positive: %v", ds.Duration)
	}

	// Вес и рост внутри Personal
	if ds.Personal.Weight <= 0 {
		return "", fmt.Errorf("weight must be greater than 0: %.2f", ds.Personal.Weight)
	}
	if ds.Personal.Height <= 0 {
		return "", fmt.Errorf("height must be greater than 0: %.2f", ds.Personal.Height)
	}

	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)

	var calories float64
	var err error

	// По умолчанию считаем ходьбу, так как TrainingType нет в структуре
	calories, err = spentenergy.WalkingSpentCalories(
		ds.Steps,
		ds.Personal.Weight,
		ds.Personal.Height,
		ds.Duration,
	)
	if err != nil {
		return "", err
	}

	info := fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	)
	return info, nil
}
