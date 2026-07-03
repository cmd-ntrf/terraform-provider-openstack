package openstack

import (
	"context"
	"fmt"

	"github.com/gophercloud/gophercloud/v2/openstack/compute/v2/servers"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const computeInstanceV2SnapshotActionName = "openstack_compute_instance_v2_snapshot"

var computeInstanceV2SnapshotActionType = tftypes.Object{
	AttributeTypes: map[string]tftypes.Type{
		"region":      tftypes.String,
		"instance_id": tftypes.String,
		"name":        tftypes.String,
		"metadata":    tftypes.Map{ElementType: tftypes.String},
	},
}

func actionComputeInstanceV2SnapshotSchema() *tfprotov5.ActionSchema {
	return &tfprotov5.ActionSchema{
		Schema: &tfprotov5.Schema{
			Block: &tfprotov5.SchemaBlock{
				Attributes: []*tfprotov5.SchemaAttribute{
					{
						Name:        "region",
						Type:        tftypes.String,
						Optional:    true,
						Description: "The region in which to create the compute client. If omitted, the provider region is used.",
					},
					{
						Name:        "instance_id",
						Type:        tftypes.String,
						Required:    true,
						Description: "The ID of the compute instance to snapshot.",
					},
					{
						Name:        "name",
						Type:        tftypes.String,
						Required:    true,
						Description: "The name for the image snapshot.",
					},
					{
						Name:        "metadata",
						Type:        tftypes.Map{ElementType: tftypes.String},
						Optional:    true,
						Description: "Metadata to attach to the created image snapshot.",
					},
				},
			},
		},
	}
}

type computeInstanceV2SnapshotActionConfig struct {
	Region     string
	InstanceID string
	Name       string
	Metadata   map[string]string
}

func decodeComputeInstanceV2SnapshotActionConfig(config *tfprotov5.DynamicValue, requireKnown bool) (computeInstanceV2SnapshotActionConfig, []*tfprotov5.Diagnostic) {
	if config == nil {
		return computeInstanceV2SnapshotActionConfig{}, []*tfprotov5.Diagnostic{
			errorDiagnostic("Missing action configuration", "The compute instance snapshot action requires configuration."),
		}
	}

	value, err := config.Unmarshal(computeInstanceV2SnapshotActionType)
	if err != nil {
		return computeInstanceV2SnapshotActionConfig{}, []*tfprotov5.Diagnostic{
			errorDiagnostic("Invalid action configuration", err.Error()),
		}
	}

	if requireKnown && !value.IsFullyKnown() {
		return computeInstanceV2SnapshotActionConfig{}, []*tfprotov5.Diagnostic{
			errorDiagnostic("Invalid action configuration", "All action configuration values must be known before the snapshot action can be invoked."),
		}
	}

	if value.IsNull() {
		return computeInstanceV2SnapshotActionConfig{}, []*tfprotov5.Diagnostic{
			errorDiagnostic("Missing action configuration", "The compute instance snapshot action requires configuration."),
		}
	}

	var values map[string]tftypes.Value
	if err := value.As(&values); err != nil {
		return computeInstanceV2SnapshotActionConfig{}, []*tfprotov5.Diagnostic{
			errorDiagnostic("Invalid action configuration", err.Error()),
		}
	}

	actionConfig := computeInstanceV2SnapshotActionConfig{}
	if diagnostics := setActionString(values, "region", false, requireKnown, &actionConfig.Region); diagnostics != nil {
		return actionConfig, diagnostics
	}
	if diagnostics := setActionString(values, "instance_id", true, requireKnown, &actionConfig.InstanceID); diagnostics != nil {
		return actionConfig, diagnostics
	}
	if diagnostics := setActionString(values, "name", true, requireKnown, &actionConfig.Name); diagnostics != nil {
		return actionConfig, diagnostics
	}

	metadata, diagnostics := actionStringMap(values, "metadata", requireKnown)
	if diagnostics != nil {
		return actionConfig, diagnostics
	}
	actionConfig.Metadata = metadata

	return actionConfig, nil
}

func setActionString(values map[string]tftypes.Value, name string, required bool, requireKnown bool, target *string) []*tfprotov5.Diagnostic {
	value, ok := values[name]
	if !ok || value.IsNull() {
		if required {
			return []*tfprotov5.Diagnostic{
				errorDiagnostic("Missing required action attribute", fmt.Sprintf("The %q attribute is required.", name)),
			}
		}
		return nil
	}
	if !value.IsKnown() {
		if requireKnown {
			return []*tfprotov5.Diagnostic{
				errorDiagnostic("Invalid action attribute", fmt.Sprintf("The %q attribute must be known before the action can be invoked.", name)),
			}
		}
		return nil
	}

	if err := value.As(target); err != nil {
		return []*tfprotov5.Diagnostic{
			errorDiagnostic("Invalid action attribute", fmt.Sprintf("The %q attribute is invalid: %s", name, err)),
		}
	}

	if required && *target == "" {
		return []*tfprotov5.Diagnostic{
			errorDiagnostic("Missing required action attribute", fmt.Sprintf("The %q attribute must not be empty.", name)),
		}
	}

	return nil
}

func actionStringMap(values map[string]tftypes.Value, name string, requireKnown bool) (map[string]string, []*tfprotov5.Diagnostic) {
	value, ok := values[name]
	if !ok || value.IsNull() {
		return nil, nil
	}
	if !value.IsKnown() {
		if requireKnown {
			return nil, []*tfprotov5.Diagnostic{
				errorDiagnostic("Invalid action attribute", fmt.Sprintf("The %q attribute must be known before the action can be invoked.", name)),
			}
		}
		return nil, nil
	}

	result := map[string]string{}
	var raw map[string]tftypes.Value
	if err := value.As(&raw); err != nil {
		return nil, []*tfprotov5.Diagnostic{
			errorDiagnostic("Invalid action attribute", fmt.Sprintf("The %q attribute is invalid: %s", name, err)),
		}
	}

	for k, v := range raw {
		if v.IsNull() || !v.IsKnown() {
			continue
		}

		var stringValue string
		if err := v.As(&stringValue); err != nil {
			return nil, []*tfprotov5.Diagnostic{
				errorDiagnostic("Invalid action attribute", fmt.Sprintf("The %q attribute contains an invalid value for key %q: %s", name, k, err)),
			}
		}
		result[k] = stringValue
	}

	return result, nil
}

func (s *computeInstanceV2SnapshotActionServer) ValidateActionConfig(ctx context.Context, req *tfprotov5.ValidateActionConfigRequest) (*tfprotov5.ValidateActionConfigResponse, error) {
	if req.ActionType != computeInstanceV2SnapshotActionName {
		return &tfprotov5.ValidateActionConfigResponse{
			Diagnostics: []*tfprotov5.Diagnostic{
				errorDiagnostic("Unsupported action", fmt.Sprintf("The %q action is not supported by this provider.", req.ActionType)),
			},
		}, nil
	}

	_, diagnostics := decodeComputeInstanceV2SnapshotActionConfig(req.Config, false)
	return &tfprotov5.ValidateActionConfigResponse{Diagnostics: diagnostics}, nil
}

func (s *computeInstanceV2SnapshotActionServer) PlanAction(ctx context.Context, req *tfprotov5.PlanActionRequest) (*tfprotov5.PlanActionResponse, error) {
	if req.ActionType != computeInstanceV2SnapshotActionName {
		return &tfprotov5.PlanActionResponse{
			Diagnostics: []*tfprotov5.Diagnostic{
				errorDiagnostic("Unsupported action", fmt.Sprintf("The %q action is not supported by this provider.", req.ActionType)),
			},
		}, nil
	}

	_, diagnostics := decodeComputeInstanceV2SnapshotActionConfig(req.Config, false)
	return &tfprotov5.PlanActionResponse{Diagnostics: diagnostics}, nil
}

func (s *computeInstanceV2SnapshotActionServer) InvokeAction(ctx context.Context, req *tfprotov5.InvokeActionRequest) (*tfprotov5.InvokeActionServerStream, error) {
	if req.ActionType != computeInstanceV2SnapshotActionName {
		return completedActionWithDiagnostics(errorDiagnostic("Unsupported action", fmt.Sprintf("The %q action is not supported by this provider.", req.ActionType))), nil
	}

	actionConfig, diagnostics := decodeComputeInstanceV2SnapshotActionConfig(req.Config, true)
	if diagnostics != nil {
		return completedActionWithDiagnostics(diagnostics...), nil
	}

	config, ok := s.provider.Meta().(*Config)
	if !ok || config == nil {
		return completedActionWithDiagnostics(errorDiagnostic("Provider not configured", "The OpenStack provider must be configured before invoking the compute instance snapshot action.")), nil
	}

	region := actionConfig.Region
	if region == "" {
		region = config.Region
	}

	computeClient, err := config.ComputeV2Client(ctx, region)
	if err != nil {
		return completedActionWithDiagnostics(errorDiagnostic("Error creating OpenStack compute client", err.Error())), nil
	}

	imageID, err := servers.CreateImage(ctx, computeClient, actionConfig.InstanceID, servers.CreateImageOpts{
		Name:     actionConfig.Name,
		Metadata: actionConfig.Metadata,
	}).ExtractImageID()
	if err != nil {
		return completedActionWithDiagnostics(errorDiagnostic("Error creating compute instance snapshot", err.Error())), nil
	}

	return &tfprotov5.InvokeActionServerStream{
		Events: func(yield func(tfprotov5.InvokeActionEvent) bool) {
			if !yield(tfprotov5.InvokeActionEvent{
				Type: tfprotov5.ProgressInvokeActionEventType{
					Message: fmt.Sprintf("Created snapshot image %q for compute instance %q.", imageID, actionConfig.InstanceID),
				},
			}) {
				return
			}

			yield(tfprotov5.InvokeActionEvent{
				Type: tfprotov5.CompletedInvokeActionEventType{},
			})
		},
	}, nil
}

func completedActionWithDiagnostics(diagnostics ...*tfprotov5.Diagnostic) *tfprotov5.InvokeActionServerStream {
	return &tfprotov5.InvokeActionServerStream{
		Events: func(yield func(tfprotov5.InvokeActionEvent) bool) {
			yield(tfprotov5.InvokeActionEvent{
				Type: tfprotov5.CompletedInvokeActionEventType{
					Diagnostics: diagnostics,
				},
			})
		},
	}
}

func errorDiagnostic(summary, detail string) *tfprotov5.Diagnostic {
	return &tfprotov5.Diagnostic{
		Severity: tfprotov5.DiagnosticSeverityError,
		Summary:  summary,
		Detail:   detail,
	}
}
