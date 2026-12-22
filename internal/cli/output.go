package cli

import (
	"encoding/json"
	"io"
	"time"

	"github.com/neur0map/glazepkg/internal/model"
)

// SchemaVersion is bumped only on non-additive JSON changes.
// Additive fields (new keys with omitempty) keep schema=1.
const SchemaVersion = 1

// envelope is the top-level shape of every --json output.
type envelope struct {
	GpkVersion string      `json:"gpk_version"`
	Schema     int         `json:"schema"`
	Data       interface{} `json:"data"`
	// Unreachable names managers that gave no answer, so an empty or short
	// result is not mistaken for "no such package".
	Unreachable []string `json:"unreachable,omitempty"`
}

// writeEnvelope serializes the envelope to w and appends a trailing newline.
// Always uses compact (non-indented) JSON.
func writeEnvelope(w io.Writer, version string, data interface{}, unreachable ...string) error {
	env := envelope{
		GpkVersion:  version,
		Schema:      SchemaVersion,
		Data:        data,
		Unreachable: unreachable,
	}
	enc := json.NewEncoder(w)
	return enc.Encode(env)
}

// cliPackage is the JSON DTO for a package emitted by the cli. It differs
// from model.Package only by including LatestVersion (which model.Package
// hides with json:"-" so it doesn't leak into snapshot files).
type cliPackage struct {
	// ID is the install name when a manager's search shows a display name
	// instead (flatpak: the app id); omitted when it equals Name.
	ID            string       `json:"id,omitempty"`
	Name          string       `json:"name"`
	Version       string       `json:"version"`
	Source        model.Source `json:"source"`
	Description   string       `json:"description,omitempty"`
	Size          string       `json:"size,omitempty"`
	SizeBytes     int64        `json:"size_bytes,omitempty"`
	Repository    string       `json:"repository,omitempty"`
	Homepage      string       `json:"homepage,omitempty"`
	DependsOn     []string     `json:"depends_on,omitempty"`
	RequiredBy    []string     `json:"required_by,omitempty"`
	InstalledAt   time.Time    `json:"installed_at"`
	LatestVersion string       `json:"latest_version,omitempty"`
	Installed     bool         `json:"installed,omitempty"`
}

func toCLIPackage(p model.Package) cliPackage {
	return cliPackage{
		ID:            p.ID,
		Name:          p.Name,
		Version:       p.Version,
		Source:        p.Source,
		Description:   p.Description,
		Size:          p.Size,
		SizeBytes:     p.SizeBytes,
		Repository:    p.Repository,
		Homepage:      p.Homepage,
		DependsOn:     p.DependsOn,
		RequiredBy:    p.RequiredBy,
		InstalledAt:   p.InstalledAt,
		LatestVersion: p.LatestVersion,
		Installed:     p.Installed,
	}
}

func toCLIPackages(ps []model.Package) []cliPackage {
	out := make([]cliPackage, len(ps))
	for i, p := range ps {
		out[i] = toCLIPackage(p)
	}
	return out
}
