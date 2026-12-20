package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

func main() {
	input := flag.String("input", "", "DAT file or directory path")
	flag.Parse()

	if *input == "" {
		log.Fatal("Usage: zktologic -input=<file.dat or directory>")
	}

	info, err := os.Stat(*input)
	if err != nil {
		log.Fatal(err)
	}

	if info.IsDir() {
		entries, err := os.ReadDir(*input)
		if err != nil {
			log.Fatal(err)
		}

		count := 0

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			if strings.EqualFold(filepath.Ext(entry.Name()), ".dat") {
				inputFile := filepath.Join(*input, entry.Name())

				if err := convertDAT(inputFile); err != nil {
					log.Printf("Failed to convert %s: %v", inputFile, err)
					continue
				}

				count++
			}
		}

		fmt.Printf("\nTotal files converted: %d\n", count)

	} else {
		if err := convertDAT(*input); err != nil {
			log.Fatal(err)
		}
	}
}

func convertDAT(inputFile string) error {

	if !strings.EqualFold(filepath.Ext(inputFile), ".dat") {
		return fmt.Errorf("input file must have .dat extension")
	}

	f, err := os.ReadFile(inputFile)
	if err != nil {
		return err
	}

	ex := excelize.NewFile()
	defer ex.Close()

	sheet := "Attendance"

	index, err := ex.NewSheet(sheet)
	if err != nil {
		return err
	}

	ex.SetActiveSheet(index)

	headers := []string{"User ID", "Punch Date", "Punch Time"}

	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		ex.SetCellValue(sheet, cell, header)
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

	ex.SetCellStyle(sheet, "A1", "C1", style)

	lines := strings.Split(string(f), "\n")
	row := 2

	for _, line := range lines {
		fields := strings.Fields(line)

		if len(fields) < 3 {
			continue
		}

		id := fields[0]
		pDate := fields[1]
		pTime := fields[2]

		ex.SetCellValue(sheet, fmt.Sprintf("A%d", row), id)
		ex.SetCellValue(sheet, fmt.Sprintf("B%d", row), pDate)
		ex.SetCellValue(sheet, fmt.Sprintf("C%d", row), pTime)

		row++
	}

	ex.SetColWidth(sheet, "A", "A", 15)
	ex.SetColWidth(sheet, "B", "B", 18)
	ex.SetColWidth(sheet, "C", "C", 15)

	outputFile := strings.TrimSuffix(inputFile, filepath.Ext(inputFile)) + ".xlsx"

	if err := ex.SaveAs(outputFile); err != nil {
		return err
	}

	fmt.Printf("Excel created: %s\n", outputFile)
	fmt.Printf("Total records: %d\n\n", row-2)

	return nil
}
