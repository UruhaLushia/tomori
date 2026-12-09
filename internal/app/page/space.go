package page

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/storage"
	"github.com/UruhaLushia/tomori/locales"
)

type SpaceData struct {
	Loading bool
	Error   string
	Report  storage.Report
}

func (s SpaceData) Blocked() bool { return s.Loading || s.Report.Check() != nil }

func SpaceSummary(data func() SpaceData) {
	ui.Dynamic(func() {
		d := data()
		if !d.Loading && d.Error == "" && len(d.Report.Volumes) == 0 {
			return
		}
		status := kit.StatusData{}
		switch {
		case d.Loading:
			status.Loading = locales.CheckingDiskSpace2()
		case d.Error != "":
			status.Hint = locales.SpaceEstimateUnavailable()
		default:
			for _, volume := range d.Report.Volumes {
				row := kit.StatusRow{Value: fmt.Sprintf(locales.EstimatedAvailable(), storage.Size(volume.Required), storage.Size(volume.Available))}
				if volume.Required > volume.Available {
					row.Kind = kit.FeedbackError
				}
				status.Rows = append(status.Rows, row)
			}
			if d.Report.Check() != nil {
				status.Error = locales.NotEnoughDiskSpace()
			}
		}
		kit.StatusSummary(status)
	})
}
