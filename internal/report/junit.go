package report

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type suite struct {
	XMLName    xml.Name   `xml:"testsuite"`
	Name       string     `xml:"name,attr"`
	Tests      int        `xml:"tests,attr"`
	Failures   int        `xml:"failures,attr"`
	Errors     int        `xml:"errors,attr"`
	Skipped    int        `xml:"skipped,attr"`
	Time       string     `xml:"time,attr"`
	Properties []property `xml:"properties>property"`
	Cases      []testcase `xml:"testcase"`
}

type property struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

type testcase struct {
	Name    string  `xml:"name,attr"`
	Class   string  `xml:"classname,attr"`
	Time    string  `xml:"time,attr"`
	Failure *string `xml:"failure,omitempty"`
	Error   *string `xml:"error,omitempty"`
	Skipped *string `xml:"skipped,omitempty"`
}

func seconds(ms int64) string { return strconv.FormatFloat(float64(ms)/1000, 'f', 3, 64) }

func (s *suite) add(class string, step Step) {
	c := testcase{Name: step.ID, Class: class, Time: seconds(step.Duration)}
	var message strings.Builder
	message.WriteString(step.Status)

	if step.HTTP != 0 {
		fmt.Fprintf(&message, " HTTP %d", step.HTTP)
	}

	for _, a := range step.Assertions {
		if a.Status != "PASSED" {
			fmt.Fprintf(&message, "; #%d %s %s", a.Index+1, a.Type, a.Status)
		}
	}

	detail := message.String()
	switch step.Status {
	case "PASSED":
	case "FAILED":
		c.Failure = &detail
		s.Failures++
	case "SKIPPED", "BLOCKED", "CANCELLED":
		c.Skipped = &detail
		s.Skipped++
	default:
		c.Error = &detail
		s.Errors++
	}

	s.Cases = append(s.Cases, c)
	s.Tests++
}

func WriteJUnit(w io.Writer, r Run) error {
	s := suite{Name: "FlowSpec", Properties: []property{
		{"run_id", r.ID}, {"parent_run_id", r.Parent}, {"status", r.Status},
		{"engine_version", r.Engine}, {"schema_version", r.Schema}, {"plan_hash", r.PlanHash},
	}}
	var duration int64

	for _, step := range r.Scenarios {
		s.add("scenario", step)
		duration += step.Duration
	}

	for _, step := range r.Cleanup {
		s.add("cleanup", step)
		duration += step.Duration
	}

	if (r.Status == "ERROR" || r.Status == "CANCELLED") && s.Errors+s.Failures == 0 {
		s.add("execution", Step{ID: "run", Status: "ERROR " + r.Status + " " + r.Code})
	}

	s.Time = seconds(duration)
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")

	return enc.Encode(s)
}
