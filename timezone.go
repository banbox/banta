package banta

import (
	"fmt"
	"log"
	"sync/atomic"
	"time"
)

var hostTimezone = time.Local
var displayLocation atomic.Pointer[time.Location]

// SetDisplayLocation sets the timezone for diagnostic output.
// A nil location restores the host timezone.
func SetDisplayLocation(location *time.Location) {
	displayLocation.Store(location)
}

func displayTimezone() *time.Location {
	if location := displayLocation.Load(); location != nil {
		return location
	}
	return hostTimezone
}

func debugLogf(format string, args ...any) {
	const layout = "2006/01/02 15:04:05.000 -07:00"
	stamp := time.Now().In(displayTimezone()).Format(layout)
	fmt.Fprintf(log.Writer(), "%s %s", stamp, fmt.Sprintf(format, args...))
}
