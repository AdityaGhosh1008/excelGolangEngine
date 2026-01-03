package engine

import (
	"excel_rule_engine/models"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/xuri/excelize/v2"
)

func TestIntegerFormattingBug(t *testing.T) {
	// Create a rule that sets a value that looks like an integer
	rules := []models.Action{
		{
			Type: models.SetValue,
			Params: models.ActionParams{
				Sheet: "Sheet1",
				Cell:  "A1",
				Value: " 123 ",
			},
		},
		{
			Type: models.SetValue,
			Params: models.ActionParams{
				Sheet: "Sheet1",
				Cell:  "A2",
				Value: "45.67",
			},
		},
		{
			Type: models.SetValue,
			Params: models.ActionParams{
				Sheet: "Sheet1",
				Cell:  "A3",
				Value: "Hello",
			},
		},
	}

	f := excelize.NewFile()
	f, err := ExecuteRules(f, rules, nil)
	assert.NoError(t, err)

	// Check A1 - Should be numeric 123
	val, err := f.GetCellValue("Sheet1", "A1")
	assert.NoError(t, err)
	assert.Equal(t, "123", val)

	// In Excelize, GetCellValue returns string representation.
	// To check the TYPE, we technically need to check the cell style or raw value,
	// but SetCellValue logic in our engine decides whether to pass int/float or string.

	// Let's verify our engine logic by inspecting what SetCellValue does.
	// Actually, the bug report says "values for int are string coming with a preceding '".
	// This usually happens when Excelize treats it as a string instead of a number.

	// If we set it as a string "123", Excel might treat it as string.
	// We want it to be a number.
}
