package transpiler

import (
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// CloudConfig represents a subset of cloud-init configuration.
type CloudConfig struct {
	Users      []CloudConfigUser `yaml:"users,omitempty"`
	Groups     []any             `yaml:"groups,omitempty"` // Can be string or map
	WriteFiles []WriteFile       `yaml:"write_files,omitempty"`
}

type CloudConfigUser struct {
	Name              string   `yaml:"name"`
	Passwd            string   `yaml:"passwd,omitempty"`
	Groups            any      `yaml:"groups,omitempty"` // Can be string or list
	SSHAuthorizedKeys []string `yaml:"ssh_authorized_keys,omitempty"`
	System            bool     `yaml:"system,omitempty"`
	PrimaryGroup      string   `yaml:"primary_group,omitempty"`
	NoCreateHome      bool     `yaml:"no_create_home,omitempty"`
}

type WriteFile struct {
	Path        string `yaml:"path"`
	Content     string `yaml:"content"`
	Owner       string `yaml:"owner,omitempty"`
	Permissions string `yaml:"permissions,omitempty"` // e.g., "0644"
	Encoding    string `yaml:"encoding,omitempty"`
}

// ButaneConfig represents a Butane configuration.
type ButaneConfig struct {
	Variant string       `yaml:"variant"`
	Version string       `yaml:"version"`
	Passwd  ButanePasswd `yaml:"passwd,omitempty"`
	Storage ButaneStorage `yaml:"storage,omitempty"`
	Systemd ButaneSystemd `yaml:"systemd,omitempty"`
}

type ButanePasswd struct {
	Users  []ButaneUser  `yaml:"users,omitempty"`
	Groups []ButaneGroup `yaml:"groups,omitempty"`
}

type ButaneUser struct {
	Name              string   `yaml:"name"`
	PasswordHash      string   `yaml:"password_hash,omitempty"`
	SSHAuthorizedKeys []string `yaml:"ssh_authorized_keys,omitempty"`
	Groups            []string `yaml:"groups,omitempty"`
	System            bool     `yaml:"system,omitempty"`
	PrimaryGroup      string   `yaml:"primary_group,omitempty"`
	NoCreateHome      bool     `yaml:"no_create_home,omitempty"`
}

type ButaneGroup struct {
	Name string `yaml:"name"`
}

type ButaneStorage struct {
	Files []ButaneFile `yaml:"files,omitempty"`
}

type ButaneFile struct {
	Path     string        `yaml:"path"`
	Mode     *int          `yaml:"mode,omitempty"`
	Contents ButaneContent `yaml:"contents,omitempty"`
	User     ButaneNodeUser `yaml:"user,omitempty"`
	Group    ButaneNodeUser `yaml:"group,omitempty"`
}

type ButaneContent struct {
	Inline string `yaml:"inline,omitempty"`
}

type ButaneNodeUser struct {
	Name string `yaml:"name,omitempty"`
}

type ButaneSystemd struct {
	Units []ButaneUnit `yaml:"units,omitempty"`
}

type ButaneUnit struct {
	Name     string `yaml:"name"`
	Enabled  bool   `yaml:"enabled,omitempty"`
	Contents string `yaml:"contents,omitempty"`
}

// Transpile converts cloud-config YAML to Butane YAML.
func Transpile(input []byte) ([]byte, error) {
	var cc CloudConfig
	if err := yaml.Unmarshal(input, &cc); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cloud-config: %w", err)
	}

	bc := ButaneConfig{
		Variant: "flatcar",
		Version: "1.1.0",
	}

	// 1. Convert Users
	for _, u := range cc.Users {
		bu := ButaneUser{
			Name:              u.Name,
			PasswordHash:      u.Passwd,
			SSHAuthorizedKeys: u.SSHAuthorizedKeys,
			System:            u.System,
			PrimaryGroup:      u.PrimaryGroup,
			NoCreateHome:      u.NoCreateHome,
		}

		if u.Groups != nil {
			switch g := u.Groups.(type) {
			case string:
				parts := strings.Split(g, ",")
				for _, p := range parts {
					if trimmed := strings.TrimSpace(p); trimmed != "" {
						bu.Groups = append(bu.Groups, trimmed)
					}
				}
			case []any:
				for _, p := range g {
					if str, ok := p.(string); ok {
						bu.Groups = append(bu.Groups, str)
					}
				}
			}
		}

		bc.Passwd.Users = append(bc.Passwd.Users, bu)
	}

	// 2. Convert Groups
	for _, g := range cc.Groups {
		switch v := g.(type) {
		case string:
			bc.Passwd.Groups = append(bc.Passwd.Groups, ButaneGroup{Name: v})
		case map[string]any:
			for k := range v {
				bc.Passwd.Groups = append(bc.Passwd.Groups, ButaneGroup{Name: k})
			}
		}
	}

	// 3. Convert Files & Systemd Units
	for _, f := range cc.WriteFiles {
		// Cluster API often writes systemd units via write_files to /etc/systemd/system/
		if strings.HasPrefix(f.Path, "/etc/systemd/system/") && strings.HasSuffix(f.Path, ".service") {
			unitName := strings.TrimPrefix(f.Path, "/etc/systemd/system/")
			// Only root level services are properly named
			if !strings.Contains(unitName, "/") {
				unit := ButaneUnit{
					Name:     unitName,
					Enabled:  true, // Assumption: CAPI usually expects them to be enabled
					Contents: f.Content,
				}
				bc.Systemd.Units = append(bc.Systemd.Units, unit)
				continue
			}
		}

		// Regular file
		bf := ButaneFile{
			Path: f.Path,
			Contents: ButaneContent{
				Inline: f.Content,
			},
		}

		if f.Permissions != "" {
			// e.g. "0644" -> 420 (decimal for octal 0644)
			mode, err := strconv.ParseInt(f.Permissions, 8, 32)
			if err == nil {
				modeInt := int(mode)
				bf.Mode = &modeInt
			}
		}


		if f.Owner != "" {
			parts := strings.Split(f.Owner, ":")
			bf.User.Name = parts[0]
			if len(parts) > 1 {
				bf.Group.Name = parts[1]
			}
		}

		bc.Storage.Files = append(bc.Storage.Files, bf)
	}

	return yaml.Marshal(&bc)
}
