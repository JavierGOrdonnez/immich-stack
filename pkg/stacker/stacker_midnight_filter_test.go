package stacker

import (
	"testing"

	"github.com/majorfi/immich-stack/pkg/utils"
	"github.com/sirupsen/logrus"
)

func TestIsMidnightTimestamp(t *testing.T) {
	tests := []struct {
		name     string
		timeStr  string
		expected bool
	}{
		{
			name:     "date-only WhatsApp stamp with millis",
			timeStr:  "2024-01-05T00:00:00.000Z",
			expected: true,
		},
		{
			name:     "midnight without fraction",
			timeStr:  "2024-01-05T00:00:00Z",
			expected: true,
		},
		{
			name:     "midnight with explicit offset",
			timeStr:  "2024-01-05T00:00:00.000+02:00",
			expected: true,
		},
		{
			name:     "midnight with six-digit fraction",
			timeStr:  "2024-01-05T00:00:00.000000Z",
			expected: true,
		},
		{
			name:     "sub-second fraction carries real time info",
			timeStr:  "2024-01-05T00:00:00.250Z",
			expected: false,
		},
		{
			name:     "one second after midnight",
			timeStr:  "2024-01-05T00:00:01.000Z",
			expected: false,
		},
		{
			name:     "one second before midnight",
			timeStr:  "2024-01-05T23:59:59.000Z",
			expected: false,
		},
		{
			name:     "regular daytime timestamp",
			timeStr:  "2025-10-10T13:14:05.945Z",
			expected: false,
		},
		{
			name:     "empty timestamp is unknown, not midnight",
			timeStr:  "",
			expected: false,
		},
		{
			name:     "unparseable timestamp is unknown, not midnight",
			timeStr:  "2024-01-05 00:00:00",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsMidnightTimestamp(tt.timeStr); got != tt.expected {
				t.Errorf("IsMidnightTimestamp(%q) = %v, expected %v", tt.timeStr, got, tt.expected)
			}
		})
	}
}

func TestExcludeMidnightAssets(t *testing.T) {
	assets := []utils.TAsset{
		{ID: "wa1", OriginalFileName: "IMG-20240105-WA0031.jpg", LocalDateTime: "2024-01-05T00:00:00.000Z"},
		{ID: "cam1", OriginalFileName: "IMG_0001.jpg", LocalDateTime: "2024-01-05T14:03:05.945Z"},
		{ID: "wa2", OriginalFileName: "IMG-20240105-WA0032.jpg", LocalDateTime: "2024-01-05T00:00:00.000Z"},
		{ID: "unknown1", OriginalFileName: "mystery.jpg", LocalDateTime: ""},
		{ID: "cam2", OriginalFileName: "IMG_0002.jpg", LocalDateTime: "2024-01-05T14:03:06.328Z"},
		{ID: "wa3", OriginalFileName: "IMG-20240105-WA0033.jpg", LocalDateTime: "2024-01-05T00:00:00.000Z"},
	}

	filtered := ExcludeMidnightAssets(assets)

	expectedIDs := []string{"cam1", "unknown1", "cam2"}
	if len(filtered) != len(expectedIDs) {
		t.Fatalf("ExcludeMidnightAssets kept %d assets, expected %d", len(filtered), len(expectedIDs))
	}
	for i, id := range expectedIDs {
		if filtered[i].ID != id {
			t.Errorf("asset %d = %s, expected %s (input order must be preserved)", i, filtered[i].ID, id)
		}
	}
}

func TestExcludeMidnightAssetsAllMidnight(t *testing.T) {
	assets := []utils.TAsset{
		{ID: "wa1", LocalDateTime: "2024-01-05T00:00:00.000Z"},
		{ID: "wa2", LocalDateTime: "2024-01-05T00:00:00.000Z"},
	}
	if filtered := ExcludeMidnightAssets(assets); len(filtered) != 0 {
		t.Errorf("expected all midnight assets to be dropped, got %d", len(filtered))
	}
}

func TestExcludeMidnightAssetsEmptyInput(t *testing.T) {
	if filtered := ExcludeMidnightAssets([]utils.TAsset{}); len(filtered) != 0 {
		t.Errorf("expected empty result for empty input, got %d assets", len(filtered))
	}
}

// TestExcludeMidnightAssetsBeforeStacking reproduces the DATA-45 production scenario:
// WhatsApp photos that share a duplicateId and a date-only (midnight) localDateTime are
// stacked together by the time window until the assets are dropped before grouping, while
// a real burst captured a few seconds apart is still stacked.
func TestExcludeMidnightAssetsBeforeStacking(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.FatalLevel)
	criteria := `{"mode":"advanced","expression":{"operator":"OR","children":[{"operator":"AND","children":[{"criteria":{"key":"duplicateId"}},{"criteria":{"key":"localDateTime","delta":{"milliseconds":86400000}}}]},{"criteria":{"key":"checksum"}}]}}`

	assets := []utils.TAsset{
		{ID: "wa1", OriginalFileName: "IMG-20240105-WA0031.jpg", DuplicateID: "dup-wa", Checksum: "c1", LocalDateTime: "2024-01-05T00:00:00.000Z"},
		{ID: "wa2", OriginalFileName: "IMG-20240105-WA0032.jpg", DuplicateID: "dup-wa", Checksum: "c2", LocalDateTime: "2024-01-05T00:00:00.000Z"},
		{ID: "wa3", OriginalFileName: "IMG-20240105-WA0033.jpg", DuplicateID: "dup-wa", Checksum: "c3", LocalDateTime: "2024-01-05T00:00:00.000Z"},
		{ID: "burst1", OriginalFileName: "_2130374.JPG", DuplicateID: "dup-burst", Checksum: "c4", LocalDateTime: "2021-02-13T14:03:05.945Z"},
		{ID: "burst2", OriginalFileName: "_2130375.JPG", DuplicateID: "dup-burst", Checksum: "c5", LocalDateTime: "2021-02-13T14:03:06.328Z"},
	}

	// Without the filter: the three WhatsApp photos chain into one stack.
	stacksWithout, err := StackBy(assets, criteria, "", "", logger)
	if err != nil {
		t.Fatalf("StackBy failed: %v", err)
	}
	if len(stacksWithout) != 2 {
		t.Fatalf("expected 2 stacks (WhatsApp + burst) without the filter, got %d", len(stacksWithout))
	}

	// With the filter: only the real burst survives; the mixed-content midnight batch is gone.
	stacksWith, err := StackBy(ExcludeMidnightAssets(assets), criteria, "", "", logger)
	if err != nil {
		t.Fatalf("StackBy failed: %v", err)
	}
	if len(stacksWith) != 1 {
		t.Fatalf("expected 1 stack (burst only) with the filter, got %d", len(stacksWith))
	}
	for _, asset := range stacksWith[0] {
		if IsMidnightTimestamp(asset.LocalDateTime) {
			t.Errorf("midnight asset %s must not appear in a stack when filtering is applied", asset.ID)
		}
	}
}
