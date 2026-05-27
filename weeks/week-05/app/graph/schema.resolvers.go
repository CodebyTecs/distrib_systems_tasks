package graph

import (
	"context"
	"strconv"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-05/app/graph/model"
)

var logs = []*model.Log{}

func (r *mutationResolver) CreateLog(ctx context.Context, input model.NewLog) (*model.Log, error) {
	log := &model.Log{
		ID:   strconv.Itoa(len(logs) + 1),
		Name: input.Name,
	}

	logs = append(logs, log)

	return log, nil
}

func (r *queryResolver) Log(ctx context.Context, id string) (*model.Log, error) {
	for _, l := range logs {
		if l.ID == id {
			return l, nil
		}
	}
	return nil, nil
}

func (r *Resolver) Mutation() MutationResolver { return &mutationResolver{r} }

func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
