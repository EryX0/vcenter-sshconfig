package handlers

import (
	"context"
	"fmt"
	"vcenter/config"
	"log/slog"
	"time"
	"sync"
	"net"
	"github.com/vmware/govmomi"
	"github.com/vmware/govmomi/find"
	"github.com/vmware/govmomi/object"
	"github.com/vmware/govmomi/view"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/soap"
	"golang.org/x/exp/slices"
)

// VMInfo stores information about a virtual machine
type VMInfo struct {
	Name         string
	IP           string
	Hostname     string
	ParentFolder string
	ProxyJump	 string
}

type VMCachedData struct {
	sync.RWMutex
	VMs map[string][]VMInfo // Key is env ("all", "prod", "beta")
}

// Use sync.Map instead of struct with RWMutex
var vmCache sync.Map // map[string][]VMInfo

func StartVMCaching(ctx context.Context, cfg *config.Config, interval time.Duration) {
	// Immediately populate cache on startup
	refreshCache(ctx, cfg)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("Stopping VM caching")
			return
		case <-ticker.C:
			slog.Info("Refreshing VM cache...")
			refreshCache(ctx, cfg)
		}
	}
}

func refreshCache(ctx context.Context, cfg *config.Config) {
	// Create a new cache map
	newCache := make(map[string][]VMInfo)
	var allVMs []VMInfo

	for _, vcenter := range cfg.Vcenters {
		vms, err := GetVMs(ctx, vcenter)
		if err != nil {
			slog.Error(fmt.Sprintf("Failed to fetch VMs for %s: %v", vcenter.Env, err))
			continue
		}

		// Store VMs per environment
		newCache[vcenter.Env] = vms
		allVMs = append(allVMs, vms...)
	}

	// Store all environments together under "all"
	newCache["all"] = allVMs

	// Save into sync.Map
	for env, vms := range newCache {
		vmCache.Store(env, vms)
	}

	slog.Info("VM cache updated successfully")
}

// CreateVMwareClient creates a client for connecting to vCenter
func CreateVMwareClient(ctx context.Context, server, username, password string) (*govmomi.Client, error) {
	urlStr := fmt.Sprintf("https://%s:%s@%s/sdk", username, password, server)
	url, err := soap.ParseURL(urlStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	client, err := govmomi.NewClient(ctx, url, true)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to vCenter: %w", err)
	}

	return client, nil
}

// GetVMs retrieves VMs from a specific vCenter configuration
func GetVMs(ctx context.Context, config config.VCenterConfig) ([]VMInfo, error) {
	client, err := CreateVMwareClient(ctx, config.Server, config.Username, config.Password)
	if err != nil {
		return nil, err
	}
	defer client.Logout(ctx)

	finder := find.NewFinder(client.Client, true)
	dc, err := finder.Datacenter(ctx, config.Datacenter)
	if err != nil {
		return nil, fmt.Errorf("datacenter '%s' not found: %w", config.Datacenter, err)
	}
	finder.SetDatacenter(dc)

	// Find the target folder
	folder, err := finder.Folder(ctx, fmt.Sprintf("/%s/vm/%s", config.Datacenter, config.Folder))
	if err != nil {
		return nil, fmt.Errorf("folder '%s' not found: %w", config.Folder, err)
	}

	// Get VMs from the folder, passing the excluded folders
	vmList, err := fetchVMs(ctx, client, folder, config)
	if err != nil {
		return nil, err
	}

	return vmList, nil
}

// GetAllVMs retrieves VMs from all vCenter configurations
func GetAllVMs(ctx context.Context, config *config.Config) ([]VMInfo, error) {
	var allVMs []VMInfo
	for _, vcenter := range config.Vcenters {
		vms, err := GetVMs(ctx, vcenter)
		if err != nil {
			return nil, err
		}
		allVMs = append(allVMs, vms...)
	}
	return allVMs, nil
}

// fetchVMs retrieves VM details from the given folder, excluding certain folders
func fetchVMs(ctx context.Context, client *govmomi.Client, folder *object.Folder, config config.VCenterConfig) ([]VMInfo, error) {
	m := view.NewManager(client.Client)

	// Create a container view of the VMs
	view, err := m.CreateContainerView(ctx, folder.Reference(), []string{"VirtualMachine"}, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create view: %w", err)
	}
	defer view.Destroy(ctx)

	var vms []mo.VirtualMachine
	err = view.Retrieve(ctx, []string{"VirtualMachine"}, []string{"name", "guest", "parent"}, &vms)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve VMs: %w", err)
	}

	// Process VMs and filter out those in excluded folders
	return processVMs(ctx, client, vms, config)
}

// processVMs filters and processes VM information, excluding VMs in certain folders
func processVMs(ctx context.Context, client *govmomi.Client, vms []mo.VirtualMachine, config config.VCenterConfig) ([]VMInfo, error) {
	var vmList []VMInfo

	for _, vm := range vms {
		if vm.Name == "elk-master3" || vm.Guest.HostName == "elk-master-3" {
			fmt.Printf("FOUND ELK MASTER 3: %s, %s, ip: %s\n", vm.Guest.HostName, vm.Name, vm.Guest.IpAddress)
		}
		if len(vm.Guest.Net) == 0 {
			continue
		}

		var ipAddress string
		for _, iface := range vm.Guest.Net {
			if iface.Network == "" {
				continue
			}

			for _, ip := range iface.IpAddress {
				parsedIP := net.ParseIP(ip)
				if parsedIP == nil || parsedIP.To4() == nil {
					continue // Skip non-IPv4 or invalid
				}
				ipAddress = ip
				break
			}
			if ipAddress != "" {
				break
			}
		}
		if ipAddress == "" {
			slog.Error(fmt.Sprintf("No valid IP address found for VM '%s'", vm.Name))
			continue
		}


		// Set hostname, fall back to VM name if no hostname is found
		hostname := vm.Guest.HostName
		if hostname == "" {
			hostname = vm.Name
		}
		if hostname == "elk-master-3" || vm.Name == "elk-master-3" {
			fmt.Printf("FOUND ELK MASTER 3: %s, %s, ip: %s\n", hostname, vm.Name, vm.Guest.IpAddress)
		}
		if hostname != vm.Name {
			slog.Warn(fmt.Sprintf("VM has a different hostname '%s' from VM name '%s', ip addr for vm: '%s'", hostname, vm.Name, vm.Guest.IpAddress))
		}

		// Ensure the parent folder reference is valid before attempting to retrieve
		if vm.Parent == nil {
			continue
		}

		// Retrieve the parent folder name
		var parentFolder mo.Folder
		err := client.RetrieveOne(ctx, *vm.Parent, []string{"name"}, &parentFolder)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve parent folder for VM '%s': %w", vm.Name, err)
		}

		// Check if the parent folder is in the excludedFolders list
		if slices.Contains(config.ExcludedFolders, parentFolder.Name) {
			continue // Skip this VM if its parent folder is excluded
		}

		duplicate := false
		for _, info := range vmList {
			if info.Name == vm.Name || info.IP == ipAddress || info.Hostname == hostname {
				slog.Error(fmt.Sprintf("VM '%s' with ip: %s has some duplicates in the vm list (%s with ip: %s), skipping duplicate", vm.Name, ipAddress, info.Name, info.IP))
				duplicate = true
				break
			}
		}
		if duplicate {
    		continue
		}
		// Add VM info to the list
		vmList = append(vmList, VMInfo{
			Name:         vm.Name,
			IP:           ipAddress,
			Hostname:     hostname,
			ParentFolder: parentFolder.Name,
			ProxyJump:    config.ProxyJump,
		})
	}

	return vmList, nil
}

