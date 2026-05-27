package saga

import (
	"context"
)

type Step struct {
	Name       string
	Action     func(ctx context.Context) error
	Compensate func(ctx context.Context) error
}

type Saga struct {
	steps []Step
}

func New(steps ...Step) *Saga {
	return &Saga{steps: steps}
}

func (s *Saga) Run(ctx context.Context) error {
	executed := make([]Step, 0, len(s.steps))

	for _, st := range s.steps {
		if err := st.Action(ctx); err != nil {
			for i := len(executed) - 1; i >= 0; i-- {
				comp := executed[i].Compensate
				if comp != nil {
					_ = comp(ctx)
				}
			}
			return err
		}
		executed = append(executed, st)
	}

	return nil
}
