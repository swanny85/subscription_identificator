package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

type FileHandler struct {
	filePath string
	fileType string
}

func NewFileHandler(filePath string) *FileHandler {
	ext := strings.ToLower(filepath.Ext(filePath))
	fileType := ""
	switch ext {
	case ".csv":
		fileType = "csv"
	case ".xls", ".xlsx":
		fileType = "excel"
	}
	return &FileHandler{
		filePath: filePath,
		fileType: fileType,
	}
}

func (fh *FileHandler) Read() ([][]string, error) {
	switch fh.fileType {
	case "csv":
		return fh.readCSV()
	case "excel":
		return fh.readExcel()
	default:
		return nil, fmt.Errorf("unsupported file type: %s", fh.fileType)
	}
}

func (fh *FileHandler) Write(data [][]string) error {
	switch fh.fileType {
	case "csv":
		return fh.writeCSV(data)
	case "excel":
		return fh.writeExcel(data)
	default:
		return fmt.Errorf("unsupported file type: %s", fh.fileType)
	}
}

func (fh *FileHandler) readCSV() ([][]string, error) {
	file, err := os.Open(fh.filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	return reader.ReadAll()
}

func (fh *FileHandler) writeCSV(data [][]string) error {
	file, err := os.Create(fh.filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	for _, row := range data {
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	return nil
}

func (fh *FileHandler) readExcel() ([][]string, error) {
	f, err := excelize.OpenFile(fh.filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("no sheets found in excel file")
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}

	return rows, nil
}

func (fh *FileHandler) writeExcel(data [][]string) error {
	f := excelize.NewFile()
	sheetName := "Sheet1"

	for i, row := range data {
		for j, cell := range row {
			cellName, err := excelize.CoordinatesToCellName(j+1, i+1)
			if err != nil {
				return err
			}
			if err := f.SetCellValue(sheetName, cellName, cell); err != nil {
				return err
			}
		}
	}

	return f.SaveAs(fh.filePath)
}