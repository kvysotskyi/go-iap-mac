package gcp

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"golang.org/x/oauth2"
	"google.golang.org/api/compute/v1"
	"google.golang.org/api/option"
)

// ListVMs lists instances in a project (all zones), optionally filtered by name or zone substring.
func ListVMs(ctx context.Context, ts oauth2.TokenSource, projectID, filter string) ([]VM, error) {
	computeService, err := compute.NewService(ctx, option.WithTokenSource(ts))
	if err != nil {
		return nil, fmt.Errorf("failed to create compute client: %w", err)
	}

	var vms []VM
	filter = strings.ToLower(filter)

	err = computeService.Instances.AggregatedList(projectID).Pages(ctx, func(page *compute.InstanceAggregatedList) error {
		for zonePath, instanceList := range page.Items {
			if instanceList.Instances == nil {
				continue
			}
			zone := zonePath
			if strings.HasPrefix(zonePath, "zones/") {
				zone = strings.TrimPrefix(zonePath, "zones/")
			}

			for _, instance := range instanceList.Instances {
				if filter != "" {
					if !strings.Contains(strings.ToLower(instance.Name), filter) &&
						!strings.Contains(strings.ToLower(zone), filter) {
						continue
					}
				}

				var privateIP string
				if len(instance.NetworkInterfaces) > 0 {
					privateIP = instance.NetworkInterfaces[0].NetworkIP
				}

				machineType := instance.MachineType
				if idx := strings.LastIndex(machineType, "/"); idx != -1 {
					machineType = machineType[idx+1:]
				}

				isWindows := false
				for _, disk := range instance.Disks {
					for _, license := range disk.Licenses {
						licenseLower := strings.ToLower(license)
						if strings.Contains(licenseLower, "windows") {
							isWindows = true
							break
						}
					}
					if isWindows {
						break
					}
				}

				vms = append(vms, VM{
					Name:        instance.Name,
					Zone:        zone,
					Status:      instance.Status,
					PrivateIP:   privateIP,
					MachineType: machineType,
					IsWindows:   isWindows,
				})
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list VMs: %w", err)
	}

	sort.Slice(vms, func(i, j int) bool {
		return vms[i].Name < vms[j].Name
	})
	return vms, nil
}
