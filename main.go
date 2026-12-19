// Command metrics-analyzer reads a date/value series from an Excel file,
// prints summary statistics and writes a line chart to a PNG file.
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"image/color"
)

type point struct {
	date  time.Time
	value float64
}

func main() {
	in := flag.String("in", "EMBI-Colombia.xlsx", "input Excel file")
	out := flag.String("out", "EMBI-Colombia.png", "output PNG chart")
	window := flag.Int("ma", 20, "moving average window (trading days)")
	flag.Parse()

	series, label, err := readSeries(*in)
	if err != nil {
		log.Fatal(err)
	}
	if len(series) < 2 {
		log.Fatalf("need at least 2 data points, got %d", len(series))
	}

	printStats(series, label)

	if err := drawChart(series, label, *window, *out); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nChart written to %s\n", *out)
}

// readSeries reads the first sheet: column A = date (YYYY-MM-DD), column B = value.
// The first row is treated as the header.
func readSeries(path string) ([]point, string, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	rows, err := f.GetRows(f.GetSheetName(0))
	if err != nil {
		return nil, "", err
	}
	if len(rows) == 0 {
		return nil, "", fmt.Errorf("%s: empty sheet", path)
	}

	label := "Value"
	if len(rows[0]) > 1 {
		label = rows[0][1]
	}

	var series []point
	for i, r := range rows[1:] {
		if len(r) < 2 || strings.TrimSpace(r[0]) == "" {
			continue
		}
		d, err := time.Parse("2006-01-02", strings.TrimSpace(r[0]))
		if err != nil {
			return nil, "", fmt.Errorf("row %d: bad date %q: %w", i+2, r[0], err)
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(r[1]), 64)
		if err != nil {
			return nil, "", fmt.Errorf("row %d: bad value %q: %w", i+2, r[1], err)
		}
		series = append(series, point{d, v})
	}
	sort.Slice(series, func(i, j int) bool { return series[i].date.Before(series[j].date) })
	return series, label, nil
}

func printStats(s []point, label string) {
	n := len(s)
	minP, maxP := s[0], s[0]
	var sum float64
	for _, p := range s {
		sum += p.value
		if p.value < minP.value {
			minP = p
		}
		if p.value > maxP.value {
			maxP = p
		}
	}
	mean := sum / float64(n)

	var sq float64
	for _, p := range s {
		sq += (p.value - mean) * (p.value - mean)
	}
	std := math.Sqrt(sq / float64(n-1))

	sorted := make([]float64, n)
	for i, p := range s {
		sorted[i] = p.value
	}
	sort.Float64s(sorted)
	median := sorted[n/2]
	if n%2 == 0 {
		median = (sorted[n/2-1] + sorted[n/2]) / 2
	}

	// Daily changes in basis points.
	var dsum, dsq float64
	bigUp, bigDown := 1, 1
	for i := 1; i < n; i++ {
		d := s[i].value - s[i-1].value
		dsum += d
		if d > s[bigUp].value-s[bigUp-1].value {
			bigUp = i
		}
		if d < s[bigDown].value-s[bigDown-1].value {
			bigDown = i
		}
	}
	dmean := dsum / float64(n-1)
	for i := 1; i < n; i++ {
		d := s[i].value - s[i-1].value
		dsq += (d - dmean) * (d - dmean)
	}
	dstd := math.Sqrt(dsq / float64(n-2))

	first, last := s[0], s[n-1]
	chg := last.value - first.value
	const df = "2006-01-02"

	fmt.Printf("Series: %s\n", label)
	fmt.Printf("Period: %s to %s (%d observations)\n\n", first.date.Format(df), last.date.Format(df), n)
	fmt.Printf("  First        %8.2f  (%s)\n", first.value, first.date.Format(df))
	fmt.Printf("  Last         %8.2f  (%s)\n", last.value, last.date.Format(df))
	fmt.Printf("  Change       %+8.2f  (%+.2f%%)\n", chg, chg/first.value*100)
	fmt.Printf("  Min          %8.2f  (%s)\n", minP.value, minP.date.Format(df))
	fmt.Printf("  Max          %8.2f  (%s)\n", maxP.value, maxP.date.Format(df))
	fmt.Printf("  Mean         %8.2f\n", mean)
	fmt.Printf("  Median       %8.2f\n", median)
	fmt.Printf("  Std dev      %8.2f\n", std)
	fmt.Printf("\nDaily changes\n")
	fmt.Printf("  Mean         %+8.2f\n", dmean)
	fmt.Printf("  Std dev      %8.2f\n", dstd)
	fmt.Printf("  Largest rise %+8.2f  (%s)\n", s[bigUp].value-s[bigUp-1].value, s[bigUp].date.Format(df))
	fmt.Printf("  Largest drop %+8.2f  (%s)\n", s[bigDown].value-s[bigDown-1].value, s[bigDown].date.Format(df))
}

func drawChart(s []point, label string, window int, out string) error {
	p := plot.New()
	p.Title.Text = "EMBI Colombia - " + label
	p.X.Label.Text = "Date"
	p.Y.Label.Text = "Spread (bps)"
	p.X.Tick.Marker = plot.TimeTicks{Format: "2006-01-02"}
	p.Add(plotter.NewGrid())

	pts := make(plotter.XYs, len(s))
	for i, pt := range s {
		pts[i].X = float64(pt.date.Unix())
		pts[i].Y = pt.value
	}
	line, err := plotter.NewLine(pts)
	if err != nil {
		return err
	}
	line.Color = color.RGBA{R: 31, G: 119, B: 180, A: 255}
	line.Width = vg.Points(1.5)
	p.Add(line)
	p.Legend.Add(label, line)

	if window > 1 && window <= len(s) {
		ma := make(plotter.XYs, 0, len(s)-window+1)
		var sum float64
		for i, pt := range s {
			sum += pt.value
			if i >= window {
				sum -= s[i-window].value
			}
			if i >= window-1 {
				ma = append(ma, plotter.XY{X: pts[i].X, Y: sum / float64(window)})
			}
		}
		maLine, err := plotter.NewLine(ma)
		if err != nil {
			return err
		}
		maLine.Color = color.RGBA{R: 255, G: 127, B: 14, A: 255}
		maLine.Width = vg.Points(1.5)
		maLine.Dashes = []vg.Length{vg.Points(5), vg.Points(3)}
		p.Add(maLine)
		p.Legend.Add(fmt.Sprintf("%d-day moving average", window), maLine)
	}
	p.Legend.Top = true
	p.Legend.Left = true
	p.Legend.XOffs = vg.Points(10)

	return p.Save(12*vg.Inch, 5*vg.Inch, out)
}
