// Package measurementpbutil provides utility functions for working with the generated protobuf type Measurement.
package measurementpbutil

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	mpb "github.com/mtraver/environmental-sensor/measurementpb"
	"github.com/mtraver/environmental-sensor/metric"
	wpb "google.golang.org/protobuf/types/known/wrapperspb"
)

var (
	// TODO(mtraver) remove when device UUID migration is complete
	deviceIDRegex = regexp.MustCompile(`^[a-z][a-z0-9+.%~_-]{2,254}$`)

	// uuidRegex matches lowercase UUIDs.
	uuidRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

func String(m *mpb.Measurement) string {
	var timestamp time.Time
	if m.GetTimestamp() != nil {
		timestamp = m.GetTimestamp().AsTime()
	}

	delay := ""
	if m.GetUploadTimestamp() != nil {
		uploadts := m.GetUploadTimestamp().AsTime()

		delay = fmt.Sprintf("(%v upload delay)", uploadts.Sub(timestamp))
	}

	values := map[metric.Key]*wpb.FloatValue{
		metric.Temp:     m.GetTemp(),
		metric.PM1:      m.GetPm1(),
		metric.PM25:     m.GetPm25(),
		metric.PM4:      m.GetPm4(),
		metric.PM10:     m.GetPm10(),
		metric.RH:       m.GetRh(),
		metric.VOCIndex: m.GetVocIndex(),
		metric.NOxIndex: m.GetNoxIndex(),
		metric.HCHO:     m.GetHcho(),
		metric.CO2:      m.GetCo2(),
	}

	var valueStrs []string
	for key, v := range values {
		if v == nil {
			continue
		}

		info := metric.All[key]
		valueStrs = append(valueStrs, fmt.Sprintf("%s=%.3f%s", info.Name, v.GetValue(), info.Unit))
	}
	sort.Strings(valueStrs)

	if len(valueStrs) == 0 {
		valueStrs = append(valueStrs, "[no measurements]")
	}

	elements := []string{m.GetDeviceId(), strings.Join(valueStrs, ", "), timestamp.Format(time.RFC3339), delay}

	// Filter out empty strings in place.
	var n int
	for _, val := range elements {
		if val != "" {
			elements[n] = val
			n++
		}
	}

	return strings.Join(elements[:n], " ")
}

// Validate validates each field of the Measurement.
func Validate(m *mpb.Measurement) error {
	if m.GetDeviceId() == "" {
		return fmt.Errorf("measurementpbutil: device_id is required")
	}

	// TODO(mtraver) remove deviceIDRegex validation when device UUID migration is complete
	if id := m.GetDeviceId(); !deviceIDRegex.MatchString(id) && !uuidRegex.MatchString(id) {
		return fmt.Errorf("measurementpbutil: device_id failed validation: %q", m.GetDeviceId())
	}

	return nil
}
