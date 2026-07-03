package openstack

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitComputeInstanceV2SnapshotActionConfigDecode(t *testing.T) {
	value := tftypes.NewValue(computeInstanceV2SnapshotActionType, map[string]tftypes.Value{
		"region":      tftypes.NewValue(tftypes.String, "RegionOne"),
		"instance_id": tftypes.NewValue(tftypes.String, "instance-id"),
		"name":        tftypes.NewValue(tftypes.String, "snapshot-name"),
		"metadata": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{
			"created_by": tftypes.NewValue(tftypes.String, "terraform"),
		}),
	})

	dynamicValue, err := tfprotov5.NewDynamicValue(computeInstanceV2SnapshotActionType, value)
	if err != nil {
		t.Fatalf("error creating dynamic value: %s", err)
	}

	actionConfig, diagnostics := decodeComputeInstanceV2SnapshotActionConfig(&dynamicValue, true)
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %#v", diagnostics)
	}

	if actionConfig.Region != "RegionOne" {
		t.Fatalf("expected RegionOne, got %q", actionConfig.Region)
	}
	if actionConfig.InstanceID != "instance-id" {
		t.Fatalf("expected instance-id, got %q", actionConfig.InstanceID)
	}
	if actionConfig.Name != "snapshot-name" {
		t.Fatalf("expected snapshot-name, got %q", actionConfig.Name)
	}
	if actionConfig.Metadata["created_by"] != "terraform" {
		t.Fatalf("expected metadata created_by=terraform, got %#v", actionConfig.Metadata)
	}
}

func TestUnitComputeInstanceV2SnapshotActionConfigDecodeAllowsUnknownDuringPlan(t *testing.T) {
	value := tftypes.NewValue(computeInstanceV2SnapshotActionType, map[string]tftypes.Value{
		"region":      tftypes.NewValue(tftypes.String, nil),
		"instance_id": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"name":        tftypes.NewValue(tftypes.String, "snapshot-name"),
		"metadata":    tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, nil),
	})

	dynamicValue, err := tfprotov5.NewDynamicValue(computeInstanceV2SnapshotActionType, value)
	if err != nil {
		t.Fatalf("error creating dynamic value: %s", err)
	}

	_, diagnostics := decodeComputeInstanceV2SnapshotActionConfig(&dynamicValue, false)
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %#v", diagnostics)
	}

	_, diagnostics = decodeComputeInstanceV2SnapshotActionConfig(&dynamicValue, true)
	if len(diagnostics) == 0 {
		t.Fatal("expected diagnostics for unknown instance_id during invoke")
	}
}
