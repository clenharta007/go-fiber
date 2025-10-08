package handlers

import (
	"bytes"
	"fiber-app/models"
	"fiber-app/services"
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/jung-kurt/gofpdf"
	"github.com/xuri/excelize/v2"
)

func InitExport(c *fiber.Ctx) error {
	users := services.GetAllUsers()
	param := c.Params("code")

	switch param {
	case "excel":
		excel := Excel(users)
		buf, err := excel.WriteToBuffer()
		if err != nil {
			return err
		}
		c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		c.Set("Content-Disposition", "attachment; filename=users.xlsx")
		return c.SendStream(buf)
	case "pdf":
		pdf := Pdf(users)
		// Write to buffer
		buf := new(bytes.Buffer)
		err := pdf.Output(buf)
		if err != nil {
			return err
		}

		c.Set("Content-Type", "application/pdf")
		c.Set("Content-Disposition", "attachment; filename=users.pdf")
		return c.SendStream(buf)
	default:
		message := "Param Not Found"
		return c.JSON(fiber.Map{
			"status":  500,
			"message": message,
		})
	}

	// return c.JSON(users)

}

func Excel(c []models.User) *excelize.File {
	f := excelize.NewFile()
	sheet := "Sheet1"
	f.SetCellValue(sheet, "A1", "ID")
	f.SetCellValue(sheet, "B1", "Name")
	f.SetCellValue(sheet, "C1", "Email")
	f.SetCellValue(sheet, "D1", "Age")

	for i, u := range c {
		row := i + 2
		f.SetCellValue(sheet, "A"+strconv.Itoa(row), u.ID)
		f.SetCellValue(sheet, "B"+strconv.Itoa(row), u.Name)
		f.SetCellValue(sheet, "C"+strconv.Itoa(row), u.Email)
		f.SetCellValue(sheet, "D"+strconv.Itoa(row), u.Age)
	}

	return f

}

func Pdf(c []models.User) *gofpdf.Fpdf {
	// Create PDF
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(40, 10, "User List")
	pdf.Ln(12)

	// Headers
	headers := []string{"ID", "Name", "Email", "Age"}

	// Prepare dynamic widths
	colWidths := make([]float64, len(headers))
	pdf.SetFont("Arial", "B", 12)

	// Start with header width
	for i, h := range headers {
		colWidths[i] = pdf.GetStringWidth(h) + 10 // padding
	}

	// Compare with data width
	pdf.SetFont("Arial", "", 12)
	for _, u := range c {
		values := []string{
			fmt.Sprintf("%d", u.ID),
			u.Name,
			u.Email,
			fmt.Sprintf("%d", u.Age),
		}
		for i, v := range values {
			w := pdf.GetStringWidth(v) + 10 // padding
			if w > colWidths[i] {
				colWidths[i] = w
			}
		}
	}

	// Print header
	pdf.SetFont("Arial", "B", 12)
	pdf.SetFillColor(200, 200, 200)
	for i, h := range headers {
		pdf.CellFormat(colWidths[i], 10, h, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	// Print rows
	pdf.SetFont("Arial", "", 12)
	for _, u := range c {
		values := []string{
			fmt.Sprintf("%d", u.ID),
			u.Name,
			u.Email,
			fmt.Sprintf("%d", u.Age),
		}
		for i, v := range values {
			pdf.CellFormat(colWidths[i], 10, v, "1", 0, "C", false, 0, "")
		}
		pdf.Ln(-1)
	}

	// Table header
	// pdf.SetFont("Arial", "B", 12)
	// pdf.SetFillColor(200, 200, 200) // gray background
	// pdf.CellFormat(20, 10, "ID", "1", 0, "C", true, 0, "")
	// pdf.CellFormat(40, 10, "Name", "1", 0, "C", true, 0, "")
	// pdf.CellFormat(40, 10, "Email", "1", 0, "C", true, 0, "")
	// pdf.CellFormat(30, 10, "Age", "1", 1, "C", true, 0, "")

	// Table rows
	// pdf.SetFont("Arial", "", 12)
	// for _, u := range c {
	// 	pdf.CellFormat(20, 10, fmt.Sprintf("%d", u.ID), "1", 0, "C", false, 0, "")
	// 	pdf.CellFormat(40, 10, u.Name, "1", 0, "L", false, 0, "")
	// 	pdf.CellFormat(40, 10, u.Email, "1", 0, "L", false, 0, "")
	// 	pdf.CellFormat(30, 10, fmt.Sprintf("%d", u.Age), "1", 1, "C", false, 0, "")
	// }

	return pdf

}
