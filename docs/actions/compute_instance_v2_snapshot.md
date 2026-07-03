# openstack_compute_instance_v2_snapshot

Creates an image snapshot of an OpenStack Compute instance by calling Nova's
`createImage` server action.

The action completes when Nova accepts the snapshot request. The created image
ID is emitted as an action progress message.

## Example Usage

```hcl
action "openstack_compute_instance_v2_snapshot" "snapshot" {
  config {
    instance_id = openstack_compute_instance_v2.instance.id
    name        = "instance-snapshot"

    metadata = {
      created_by = "terraform"
    }
  }
}
```

## Argument Reference

* `region` - (Optional) The region in which to create the compute client. If
  omitted, the provider region is used.
* `instance_id` - (Required) The ID of the compute instance to snapshot.
* `name` - (Required) The name for the image snapshot.
* `metadata` - (Optional) Metadata to attach to the created image snapshot.
