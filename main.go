package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

func main() {
	input := flag.String("input", "", "DAT file or directory path")
	flag.Parse()

	if *input == "" {
		fmt.Fprintln(os.Stderr, "Usage: zktologic -input=<file.dat or directory>")
		os.Exit(1)
	}

	info, err := os.Stat(*input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if info.IsDir() {
		entries, err := os.ReadDir(*input)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		converted := 0
		failed := 0

		for _, entry := range entries {
			if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".dat") {
				continue
			}

			inputFile := filepath.Join(*input, entry.Name())
			if err := convertDAT(inputFile); err != nil {
				fmt.Fprintf(os.Stderr, "Failed to convert %s: %v\n", inputFile, err)
				failed++
				continue
			}

			converted++
		}

		fmt.Printf("Total files converted: %d\n", converted)
		if failed > 0 {
			fmt.Fprintf(os.Stderr, "Total files failed: %d\n", failed)
			os.Exit(1)
		}
		return
	}

	if err := convertDAT(*input); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func convertDAT(inputFile string) error {
	if !strings.EqualFold(filepath.Ext(inputFile), ".dat") {
		return fmt.Errorf("input file must have .dat extension")
	}

	f, err := os.Open(inputFile)
	if err != nil {
		return err
	}
	defer f.Close()

	ex := excelize.NewFile()
	defer func() {
		_ = ex.Close()
	}()

	const sheet = "Attendance"
	if err := ex.SetSheetName("Sheet1", sheet); err != nil {
		return err
	}

	headers := []string{"User ID", "Punch Date", "Punch Time"}
	for i, header := range headers {
		cell, err := excelize.CoordinatesToCellName(i+1, 1)
		if err != nil {
			return err
		}
		if err := ex.SetCellValue(sheet, cell, header); err != nil {
			return err
		}
	}

	style, err := ex.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Color: "FFFFFF",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"4472C4"},
			Pattern: 1,
		},
	})
	if err != nil {
		return err
	}

	if err := ex.SetCellStyle(sheet, "A1", "C1", style); err != nil {
		return err
	}

	scanner := bufio.NewScanner(f)
	row := 2
	skipped := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 3 {
			skipped++
			continue
		}

		values := []string{fields[0], fields[1], fields[2]}
		for col, val := range values {
			cell, err := excelize.CoordinatesToCellName(col+1, row)
			if err != nil {
				return err
			}
			if err := ex.SetCellValue(sheet, cell, val); err != nil {
				return err
			}
		}

		row++
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	colWidths := map[string]float64{
		"A": 15,
		"B": 18,
		"C": 15,
	}
	for col, width := range colWidths {
		if err := ex.SetColWidth(sheet, col, col, width); err != nil {
			return err
		}
	}

	outputFile := strings.TrimSuffix(inputFile, filepath.Ext(inputFile)) + ".xlsx"
	if err := ex.SaveAs(outputFile); err != nil {
		return err
	}

	fmt.Printf("Excel created: %s\n", outputFile)
	fmt.Printf("Total records: %d\n", row-2)
	if skipped > 0 {
		fmt.Printf("Skipped malformed lines: %d\n", skipped)
	}
	fmt.Println()

	return nil
}
