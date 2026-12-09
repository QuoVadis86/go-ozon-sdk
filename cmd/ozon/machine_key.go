package main

import (
	"crypto/sha256"
	"errors"
	"os"
	"os/exec"
	"os/user"
	"regexp"
	"runtime"
	"strings"
)

// machineKey is stable across CLI reinstalls while the OS machine identity and
// user identity stay the same. Neither identity is secret; this vault only
// protects against casual disclosure of a copied config file.
func machineKey() ([]byte, error) {
	machineID, err := platformMachineID()
	if err != nil {
		return nil, err
	}
	currentUser, err := user.Current()
	if err != nil || currentUser.Uid == "" {
		return nil, errors.New("cannot determine current user identity")
	}
	return deriveMachineKey(machineID, currentUser.Uid), nil
}

func deriveMachineKey(machineID, userID string) []byte {
	sum := sha256.Sum256([]byte("go-ozon-sdk/profile-vault/v1\x00" + machineID + "\x00" + userID))
	return sum[:]
}

func platformMachineID() (string, error) {
	switch runtime.GOOS {
	case "linux":
		for _, path := range []string{"/etc/machine-id", "/var/lib/dbus/machine-id"} {
			data, err := os.ReadFile(path)
			if err == nil && strings.TrimSpace(string(data)) != "" {
				return strings.TrimSpace(string(data)), nil
			}
		}
	case "darwin":
		output, err := exec.Command("ioreg", "-rd1", "-c", "IOPlatformExpertDevice").Output()
		if err == nil {
			match := regexp.MustCompile(`"IOPlatformUUID"\s*=\s*"([^"]+)"`).FindSubmatch(output)
			if len(match) == 2 {
				return string(match[1]), nil
			}
		}
	case "windows":
		output, err := exec.Command("reg", "query", `HKLM\SOFTWARE\Microsoft\Cryptography`, "/v", "MachineGuid").Output()
		if err == nil {
			for _, line := range strings.Split(string(output), "\n") {
				fields := strings.Fields(line)
				if len(fields) >= 3 && strings.EqualFold(fields[0], "MachineGuid") {
					return fields[len(fields)-1], nil
				}
			}
		}
	}
	return "", errors.New("cannot determine a stable machine identity on this system")
}
