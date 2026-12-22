package stacker

import (
	"time"

	"github.com/majorfi/immich-stack/pkg/utils"
)

/**************************************************************************************************
** IsMidnightTimestamp reports whether a localDateTime string has a time-of-day of exactly
** 00:00:00 (RFC3339/RFC3339Nano, as returned by the Immich API).
**
** Date-only timestamps — what Immich stores when the source file has a capture date but no
** capture time (common for WhatsApp downloads) — land on exactly midnight and are reported as
** true. Values with a sub-second fraction (e.g. "00:00:00.250Z") carry real EXIF time
** information, so they are NOT treated as midnight; values that are empty or unparseable are
** kept as well, since "unknown" is not the same as "midnight".
**
** @param timeStr - localDateTime string in RFC3339/RFC3339Nano format
** @return bool - true when the timestamp is exactly midnight with no sub-second fraction
**************************************************************************************************/
func IsMidnightTimestamp(timeStr string) bool {
	if timeStr == "" {
		return false
	}
	parsed, err := time.Parse(time.RFC3339Nano, timeStr)
	if err != nil {
		return false
	}
	return parsed.Hour() == 0 && parsed.Minute() == 0 && parsed.Second() == 0 && parsed.Nanosecond() == 0
}

/**************************************************************************************************
** ExcludeMidnightAssets drops assets whose localDateTime is exactly 00:00:00 before grouping.
** Without this, every date-only asset of one calendar day looks like it was captured at the
** same instant, so a time-window criterion stacks whole WhatsApp batches of mixed content.
**
** Order of the remaining assets is preserved. Assets with empty or unparseable timestamps
** pass through untouched.
**
** @param assets - Assets fetched from Immich
** @return []utils.TAsset - Assets without those at exactly midnight
**************************************************************************************************/
func ExcludeMidnightAssets(assets []utils.TAsset) []utils.TAsset {
	filtered := make([]utils.TAsset, 0, len(assets))
	for _, asset := range assets {
		if IsMidnightTimestamp(asset.LocalDateTime) {
			continue
		}
		filtered = append(filtered, asset)
	}
	return filtered
}
