package workflow

import (
	"context"
	"time"
)

const (
	OnboardingName         = "onboarding"
	OnboardingStateWelcome = "welcome"
	OnboardingStateProfile = "collect_profile"
	OnboardingStateDone    = "done"
)

// OnboardingFlow demonstrates explicit states for a multi-step conversation.
type OnboardingFlow struct {
	store StateStore
}

func NewOnboardingFlow(store StateStore) *OnboardingFlow {
	return &OnboardingFlow{store: store}
}

func (f *OnboardingFlow) Start(ctx context.Context, conversationID string) (State, error) {
	st := State{
		ConversationID: conversationID,
		Name:           OnboardingName,
		Step:           OnboardingStateWelcome,
		Data:           map[string]any{},
		UpdatedAt:      time.Now().UTC(),
	}
	if err := f.store.Save(ctx, st); err != nil {
		return State{}, err
	}
	return st, nil
}

func (f *OnboardingFlow) Continue(ctx context.Context, current State, input string) (State, error) {
	next := current
	switch current.Step {
	case OnboardingStateWelcome:
		next.Step = OnboardingStateProfile
		next.Data["intro_ack"] = input
	case OnboardingStateProfile:
		next.Step = OnboardingStateDone
		next.Data["profile"] = input
	default:
		next.Step = OnboardingStateDone
	}
	next.UpdatedAt = time.Now().UTC()
	if err := f.store.Save(ctx, next); err != nil {
		return State{}, err
	}
	return next, nil
}
