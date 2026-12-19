# metrics-analyzer

A Go command that reads a daily time series from an Excel file, prints summary statistics and draws a line chart with a moving average.

It ships with Colombia's EMBI spread ("Riesgo País") as sample data.

![EMBI Colombia chart](EMBI-Colombia.png)

## Requirements

- Go 1.27.5 or later

Dependencies are downloaded automatically on the first run:

- [excelize](https://github.com/xuri/excelize) to read `.xlsx` files
- [gonum/plot](https://github.com/gonum/plot) to draw the chart

## Usage

Run from the project folder:

```
go run .
```

This reads `EMBI-Colombia.xlsx`, prints the statistics and writes the chart to `EMBI-Colombia.png`.

### Options

| Flag   | Default              | Description                                  |
|--------|----------------------|----------------------------------------------|
| `-in`  | `EMBI-Colombia.xlsx` | Input Excel file                             |
| `-out` | `EMBI-Colombia.png`  | Output PNG chart                             |
| `-ma`  | `20`                 | Moving average window in trading days. Use `0` or `1` to hide it |

Example with another file and a 10-day moving average:

```
go run . -in other.xlsx -out other.png -ma 10
```

To build a standalone executable:

```
go build -o metrics-analyzer.exe .
.\metrics-analyzer.exe -ma 10
```

### Input format

The script reads the first sheet of the workbook:

- Row 1 is the header. The header of column B is used as the series name.
- Column A holds the date as text in `YYYY-MM-DD` format.
- Column B holds the numeric value.

Rows with an empty date are skipped. Rows don't need to be in date order because the script sorts them.

| Fecha      | Riesgo País |
|------------|-------------|
| 2026-06-22 | 181.37      |
| 2026-06-23 | 187.57      |

### Output

The script prints levels and daily changes to the console:

```
Series: Riesgo País
Period: 2026-06-22 to 2026-12-17 (124 observations)

  First          181.37  (2026-06-22)
  Last           254.62  (2026-12-17)
  Change         +73.25  (+40.39%)
  Min            179.26  (2026-07-17)
  Max            268.42  (2026-12-15)
  Mean           212.51
  Median         205.57
  Std dev         25.22

Daily changes
  Mean            +0.60
  Std dev          4.64
  Largest rise   +17.80  (2026-11-20)
  Largest drop   -17.75  (2026-11-27)
```

It also writes a 12 x 5 inch PNG chart with the series and its moving average.

The chart title and y-axis label ("EMBI Colombia", "Spread (bps)") are fixed in `main.go`. Edit `drawChart` if you plot a different series.

## Data source

`EMBI-Colombia.xlsx` was taken from [Datulis: Riesgo país Colombia](https://datulis.com/monetario-y-financiero/riesgo-pais/colombia).

## License

See [LICENSE](LICENSE).
