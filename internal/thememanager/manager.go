// Package thememanager describes read-only discovery of externally managed themes.
package thememanager

import "context"

// Manager inspects the local session or configuration once per generation run.
// An empty successful list means discovery found no managed targets. An error
// means the state is unknown. The caller decides whether to report or skip an output.
type Manager interface {
	ID() string
	Detect(context.Context) (bool, error)
	ListManaged(context.Context) ([]ManagedTarget, error)
}

// ManagedTarget preserves the manager's identifier for reporting. TargetID is
// the corresponding Tinct target when known. Return one record per target.
//
// Examples from Noctalia:
//   - luciole -> luciole: exact ID match. Both write the live luciole/colors.toml.
//     An export to a separate directory does not collide.
//   - qt -> qt5 and qt6: one manager ID covers two Tinct targets. Noctalia writes
//     qt5ct/colors/noctalia.conf and qt6ct/colors/noctalia.conf. Tinct writes
//     tinct.conf alongside each. These aliases identify overlap, not a file conflict.
//   - kcolorscheme -> kde-plasma: both integrate with KDE's active colour scheme.
//     Comparing generated filenames alone misses the scheme-selection step.
//
// Manager-specific aliases belong in the adapter. An external output plugin
// with a different package name can declare the same TargetID independently.
// A user-named template with no known target can report Paths alone.
type ManagedTarget struct {
	// Description describes a non-template integration, such as greeter sync.
	Description  string
	AdvisoryOnly bool
	Hint         string
	SourceID     string
	TargetID     string
	Paths        []string
}
