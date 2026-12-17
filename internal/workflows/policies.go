package workflows

import (
	"time"

	temporalsdk_temporal "go.temporal.io/sdk/temporal"
	temporalsdk_workflow "go.temporal.io/sdk/workflow"

	"github.com/artefactual-sdps/sfa-enduro-workflows/internal/config"
	"github.com/artefactual-sdps/sfa-enduro-workflows/internal/timeouts"
)

// Default StartToCloseTimeout values for each activity policy.
const (
	defaultLocalTimeout            = time.Second * 10
	defaultLongLivedRequestTimeout = time.Hour * 2
	defaultFilesystemTimeout       = time.Hour * 2
	defaultAPISTimeout             = time.Hour
	defaultAPISPollTimeout         = time.Hour * 24
)

// policies provides workflow contexts with activity options, using the
// configured StartToCloseTimeout values.
type policies struct {
	localTimeout            time.Duration
	longLivedRequestTimeout time.Duration
	filesystemTimeout       time.Duration
	apisTimeout             time.Duration
	apisPollTimeout         time.Duration
}

// defaultPolicies returns policies using the default timeout values.
func defaultPolicies() policies {
	return policies{
		localTimeout:            defaultLocalTimeout,
		longLivedRequestTimeout: defaultLongLivedRequestTimeout,
		filesystemTimeout:       defaultFilesystemTimeout,
		apisTimeout:             defaultAPISTimeout,
		apisPollTimeout:         defaultAPISPollTimeout,
	}
}

// newPreprocessingPolicies returns policies with the preprocessing workflow
// timeouts applied; other timeouts use their default values.
func newPreprocessingPolicies(cfg config.PreprocessingActivityTimeouts) policies {
	p := defaultPolicies()
	p.localTimeout = timeouts.Resolve(cfg.Local, defaultLocalTimeout)
	p.filesystemTimeout = timeouts.Resolve(cfg.Filesystem, defaultFilesystemTimeout)
	p.apisTimeout = timeouts.Resolve(cfg.APIS, defaultAPISTimeout)
	p.apisPollTimeout = timeouts.Resolve(cfg.APISPoll, defaultAPISPollTimeout)

	return p
}

// newPoststoragePolicies returns policies with the poststorage workflows
// timeouts applied; other timeouts use their default values.
func newPoststoragePolicies(cfg config.PoststorageActivityTimeouts) policies {
	p := defaultPolicies()
	p.longLivedRequestTimeout = timeouts.Resolve(cfg.LongLivedRequest, defaultLongLivedRequestTimeout)
	p.filesystemTimeout = timeouts.Resolve(cfg.Filesystem, defaultFilesystemTimeout)
	p.apisTimeout = timeouts.Resolve(cfg.APIS, defaultAPISTimeout)
	p.apisPollTimeout = timeouts.Resolve(cfg.APISPoll, defaultAPISPollTimeout)

	return p
}

// Local returns a workflow context with local activity options.
func (p policies) Local(ctx temporalsdk_workflow.Context) temporalsdk_workflow.Context {
	return temporalsdk_workflow.WithLocalActivityOptions(
		ctx,
		temporalsdk_workflow.LocalActivityOptions{
			StartToCloseTimeout: p.localTimeout,
			RetryPolicy: &temporalsdk_temporal.RetryPolicy{
				InitialInterval:    time.Second,
				BackoffCoefficient: 2,
				MaximumAttempts:    3,
			},
		},
	)
}

// LongLivedRequest returns a workflow context with activity
// options suited for long-running activities without heartbeats
func (p policies) LongLivedRequest(ctx temporalsdk_workflow.Context) temporalsdk_workflow.Context {
	return temporalsdk_workflow.WithActivityOptions(ctx, temporalsdk_workflow.ActivityOptions{
		StartToCloseTimeout: p.longLivedRequestTimeout,
		RetryPolicy: &temporalsdk_temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2,
			MaximumAttempts:    5,
			NonRetryableErrorTypes: []string{
				"TemporalTimeout:StartToClose",
			},
		},
	})
}

// Filesystem returns a workflow context with activity
// options suited for activities like disk operations that should not
// require a retry policy attached.
func (p policies) Filesystem(ctx temporalsdk_workflow.Context) temporalsdk_workflow.Context {
	return temporalsdk_workflow.WithActivityOptions(ctx, temporalsdk_workflow.ActivityOptions{
		StartToCloseTimeout: p.filesystemTimeout,
		RetryPolicy: &temporalsdk_temporal.RetryPolicy{
			MaximumAttempts: 1,
		},
	})
}

// APIS returns a workflow context with activity options suited for APIS
// requests.
func (p policies) APIS(ctx temporalsdk_workflow.Context) temporalsdk_workflow.Context {
	return temporalsdk_workflow.WithActivityOptions(ctx, temporalsdk_workflow.ActivityOptions{
		StartToCloseTimeout: p.apisTimeout,
		RetryPolicy: &temporalsdk_temporal.RetryPolicy{
			InitialInterval:    time.Second * 5,
			BackoffCoefficient: 2,
			MaximumAttempts:    3,
		},
	})
}

// APISPoll returns a workflow context with activity options suited for
// polling APIS with heartbeats.
func (p policies) APISPoll(ctx temporalsdk_workflow.Context) temporalsdk_workflow.Context {
	return temporalsdk_workflow.WithActivityOptions(ctx, temporalsdk_workflow.ActivityOptions{
		StartToCloseTimeout: p.apisPollTimeout,
		HeartbeatTimeout:    time.Minute,
		RetryPolicy: &temporalsdk_temporal.RetryPolicy{
			InitialInterval:    time.Second * 5,
			BackoffCoefficient: 2,
			MaximumAttempts:    3,
		},
	})
}
