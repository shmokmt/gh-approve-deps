package approvedeps

import (
	"testing"
)

func TestCompareUpdateType(t *testing.T) {
	tests := []struct {
		name string
		from string
		to   string
		want UpdateType
	}{
		{
			name: "Patch update",
			from: "1.2.3",
			to:   "1.2.4",
			want: UpdateTypePatch,
		},
		{
			name: "Minor update",
			from: "1.2.3",
			to:   "1.3.0",
			want: UpdateTypeMinor,
		},
		{
			name: "Major update",
			from: "1.2.3",
			to:   "2.0.0",
			want: UpdateTypeMajor,
		},
		{
			name: "Unknown when from is empty",
			from: "",
			to:   "1.2.3",
			want: UpdateTypeUnknown,
		},
		{
			name: "Unknown when invalid from version",
			from: "invalid",
			to:   "1.2.3",
			want: UpdateTypeUnknown,
		},
		{
			name: "Unknown when invalid to version",
			from: "1.2.3",
			to:   "invalid",
			want: UpdateTypeUnknown,
		},
		{
			name: "Same version",
			from: "1.2.3",
			to:   "1.2.3",
			want: UpdateTypeUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CompareUpdateType(tt.from, tt.to)
			if got != tt.want {
				t.Errorf("CompareUpdateType(%q, %q) = %v, want %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestIsAllowed(t *testing.T) {
	tests := []struct {
		name       string
		updateType UpdateType
		level      AllowedLevel
		want       bool
	}{
		// PatchOnly level
		{"patch allowed at PatchOnly", UpdateTypePatch, PatchOnly, true},
		{"minor not allowed at PatchOnly", UpdateTypeMinor, PatchOnly, false},
		{"major not allowed at PatchOnly", UpdateTypeMajor, PatchOnly, false},
		{"patchOrMinor not allowed at PatchOnly", UpdateTypePatchOrMinor, PatchOnly, false},
		{"unknown not allowed at PatchOnly", UpdateTypeUnknown, PatchOnly, false},

		// MinorOrPatch level
		{"patch allowed at MinorOrPatch", UpdateTypePatch, MinorOrPatch, true},
		{"minor allowed at MinorOrPatch", UpdateTypeMinor, MinorOrPatch, true},
		{"major not allowed at MinorOrPatch", UpdateTypeMajor, MinorOrPatch, false},
		{"patchOrMinor not allowed at MinorOrPatch", UpdateTypePatchOrMinor, MinorOrPatch, false},
		{"unknown not allowed at MinorOrPatch", UpdateTypeUnknown, MinorOrPatch, false},

		// AllUpdates level
		{"patch allowed at AllUpdates", UpdateTypePatch, AllUpdates, true},
		{"minor allowed at AllUpdates", UpdateTypeMinor, AllUpdates, true},
		{"major allowed at AllUpdates", UpdateTypeMajor, AllUpdates, true},
		{"patchOrMinor allowed at AllUpdates", UpdateTypePatchOrMinor, AllUpdates, true},
		{"unknown allowed at AllUpdates", UpdateTypeUnknown, AllUpdates, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsAllowed(tt.updateType, tt.level)
			if got != tt.want {
				t.Errorf("IsAllowed(%v, %v) = %v, want %v", tt.updateType, tt.level, got, tt.want)
			}
		})
	}
}
