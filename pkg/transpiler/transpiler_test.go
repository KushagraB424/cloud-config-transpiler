package transpiler

import (
	"strings"
	"testing"
)

func TestTranspile(t *testing.T) {
	input := []byte(`
users:
  - name: admin
    groups: sudo, docker
    ssh_authorized_keys:
      - ssh-rsa AAAAB3...
groups:
  - mygroup
write_files:
  - path: /etc/systemd/system/kubelet.service
    content: |
      [Unit]
      Description=Kubelet
    owner: root:root
    permissions: "0644"
  - path: /etc/motd
    content: "Welcome to Flatcar"
    permissions: "0644"
`)

	output, err := Transpile(input)
	if err != nil {
		t.Fatalf("Transpile failed: %v", err)
	}

	outStr := string(output)

	if !strings.Contains(outStr, "variant: flatcar") {
		t.Errorf("Missing variant in output: %s", outStr)
	}
	if !strings.Contains(outStr, "version: 1.1.0") {
		t.Errorf("Missing version in output")
	}

	// Check Users
	if !strings.Contains(outStr, "name: admin") {
		t.Errorf("Missing user admin")
	}
	if !strings.Contains(outStr, "- sudo") || !strings.Contains(outStr, "- docker") {
		t.Errorf("Missing user groups")
	}

	// Check Groups
	if !strings.Contains(outStr, "name: mygroup") {
		t.Errorf("Missing custom group")
	}

	// Check Systemd
	if !strings.Contains(outStr, "name: kubelet.service") {
		t.Errorf("Missing kubelet.service unit")
	}
	if !strings.Contains(outStr, "Description=Kubelet") {
		t.Errorf("Missing unit content")
	}

	// Check Files
	if !strings.Contains(outStr, "path: /etc/motd") {
		t.Errorf("Missing /etc/motd file")
	}
	if !strings.Contains(outStr, "mode: 420") {
		t.Errorf("Missing file mode 420 (0644)")
	}
}
