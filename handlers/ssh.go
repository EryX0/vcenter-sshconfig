package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
)


func SSHConfigHandler(w http.ResponseWriter, r *http.Request) {
	ssh_user := r.URL.Query().Get("user")
	vcEnv := r.URL.Query().Get("env")

	if ssh_user == "" {
		http.Error(w, "No SSH user provided", http.StatusBadRequest)
		return
	}

	if vcEnv == "" {
		vcEnv = "all"
	}

	// Read from sync.Map
	value, exists := vmCache.Load(vcEnv)
	if !exists {
		http.Error(w, fmt.Sprintf("Unknown environment: %s", vcEnv), http.StatusBadRequest)
		return
	}

	vmList, ok := value.([]VMInfo)
	if !ok {
		http.Error(w, "Invalid VM cache data", http.StatusInternalServerError)
		return
	}

	sshConfig := generateSSHConfig(ssh_user, vmList)
	_, err := w.Write([]byte(sshConfig))
	if err != nil {
		slog.Error(fmt.Sprint("Failed to write SSH config:", err))
		http.Error(w, "Failed to write SSH config", http.StatusInternalServerError)
	}
}


func generateSSHConfig(user string, vmList []VMInfo) string {
	var sshConfig string
	// Generate SSH config
	// usedParentFolders := make(map[string]bool)
	for _, vm := range vmList {
		sshConfig += fmt.Sprintf("Host %s\n", vm.Hostname)
		sshConfig += fmt.Sprintf("    user %s\n", user)
		sshConfig += fmt.Sprintf("    hostname %s\n", vm.IP)
		if vm.Hostname != vm.ProxyJump {
			sshConfig += fmt.Sprintf("    proxyjump %s\n",vm.ProxyJump)
		}
		sshConfig += "\n"
	}
	slog.Info(fmt.Sprintf("SSH config generated for %s", user))
	return sshConfig
}