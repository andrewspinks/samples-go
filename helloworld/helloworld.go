package helloworld

import (
	"context"
	"time"

	"github.com/pkg/errors"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/workflow"
)

// Workflow is a Hello World workflow definition.
func Workflow(ctx workflow.Context, name string) (string, error) {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 100 * time.Second,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	logger := workflow.GetLogger(ctx)
	logger.Info("HelloWorld workflow started", "name", name)

	cancel, cancelFunc := workflow.WithCancel(ctx)
	var myErr error
	workflow.Go(ctx, func(ctx workflow.Context) {
		var result string
		myErr = workflow.ExecuteActivity(cancel, Activity, name).Get(ctx, &result)
	})
	_ = workflow.Sleep(ctx, 5*time.Second)
	cancelFunc()

	_ = workflow.Await(ctx, func() bool {
		return myErr != nil
	})
	if myErr != nil {
		logger.Info("%b", "**** Is err canceled", errors.Is(myErr, workflow.ErrCanceled))
		logger.Error("HelloWorld workflow failed", "error", myErr)
		return "", myErr
	}
	return "hello", nil
}

func Activity(ctx context.Context, name string) (string, error) {
	logger := activity.GetLogger(ctx)
	for {
		time.Sleep(1 * time.Second)
		activity.RecordHeartbeat(ctx)
	}

	logger.Info("Activity", "name", name)
	return "Hello " + name + "!", nil
}
