package engine

import (
	"bytes"
	"excel_rule_engine/models"
	"fmt"
	"strconv"
	"strings"
	"text/template"

	"github.com/xuri/excelize/v2"
)

// ExecutionContext holds the state for rule execution
type ExecutionContext struct {
	Variables map[string]interface{}
	Data      map[string]interface{}
}

// NewExecutionContext creates a new context with initial data
func NewExecutionContext(data map[string]interface{}) *ExecutionContext {
	if data == nil {
		data = make(map[string]interface{})
	}
	return &ExecutionContext{
		Variables: make(map[string]interface{}),
		Data:      data,
	}
}

// Get returns a value from Variables or Data
func (c *ExecutionContext) Get(key string) interface{} {
	if val, ok := c.Variables[key]; ok {
		return val
	}
	if val, ok := c.Data[key]; ok {
		return val
	}
	return nil
}

// SetVariable sets a variable in the context
func (c *ExecutionContext) SetVariable(key string, value interface{}) {
	c.Variables[key] = value
}

// evaluateString processes a string template using the current context
func (c *ExecutionContext) evaluateString(tmplStr string) (string, error) {
	if !strings.Contains(tmplStr, "{{") {
		return tmplStr, nil
	}

	// Create a combined map for the template execution
	data := make(map[string]interface{})
	for k, v := range c.Data {
		data[k] = v
	}
	for k, v := range c.Variables {
		data[k] = v
	}

	// Helper for type conversion
	toInt := func(v interface{}) int {
		switch val := v.(type) {
		case int:
			return val
		case float64:
			return int(val)
		case string:
			var i int
			// Handle "2" or "2.0"
			if strings.Contains(val, ".") {
				var f float64
				fmt.Sscanf(val, "%f", &f)
				return int(f)
			}
			fmt.Sscanf(val, "%d", &i)
			return i
		default:
			return 0
		}
	}

	funcMap := template.FuncMap{
		"add": func(a, b interface{}) int {
			return toInt(a) + toInt(b)
		},
		"sub": func(a, b interface{}) int {
			return toInt(a) - toInt(b)
		},
		"mul": func(a, b interface{}) int {
			return toInt(a) * toInt(b)
		},
		"div": func(a, b interface{}) int {
			bVal := toInt(b)
			if bVal == 0 {
				return 0
			}
			return toInt(a) / bVal
		},
		"index": func(arr interface{}, idx interface{}) interface{} {
			i := toInt(idx)
			if list, ok := arr.([]interface{}); ok {
				if i >= 0 && i < len(list) {
					return list[i]
				}
			}
			return nil
		},
		"col_name": func(i interface{}) string {
			val := toInt(i)
			name, _ := excelize.ColumnNumberToName(val)
			return name
		},
	}

	tmpl, err := template.New("expr").Funcs(funcMap).Parse(tmplStr)
	if err != nil {
		fmt.Printf("Template Parse Error: %v for %s\n", err, tmplStr)
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		fmt.Printf("Template Execute Error: %v for %s\n", err, tmplStr)
		return "", err
	}

	return buf.String(), nil
}

// resolveValue resolves interface{} values (handling string templates)
func (c *ExecutionContext) resolveValue(val interface{}) (interface{}, error) {
	strVal, ok := val.(string)
	if ok {
		return c.evaluateString(strVal)
	}
	return val, nil
}

// ExecuteRules takes a file (or creates one) and applies the given actions
// It now accepts an optional data map for context
func ExecuteRules(f *excelize.File, rules []models.Action, data map[string]interface{}) (*excelize.File, error) {
	if f == nil {
		f = excelize.NewFile()
	}

	ctx := NewExecutionContext(data)
	err := executeActions(ctx, f, rules)
	return f, err
}

// executeActions is the recursive core function
func executeActions(ctx *ExecutionContext, f *excelize.File, rules []models.Action) error {
	for _, action := range rules {
		var err error

		// Parse string params with context
		sheet, _ := ctx.evaluateString(action.Params.Sheet)
		cell, _ := ctx.evaluateString(action.Params.Cell)
		name, _ := ctx.evaluateString(action.Params.Name)

		switch action.Type {
		case models.CreateSheet:
			if name != "" {
				_, err = f.NewSheet(name)
			}
		case models.RenameSheet:
			if sheet != "" && name != "" {
				err = f.SetSheetName(sheet, name)
			}
		case models.SetValue:
			val, _ := ctx.resolveValue(action.Params.Value)

			// Try to convert string to float if it looks like a number
			if strVal, ok := val.(string); ok {
				// Trim whitespace to ensure clean parsing
				trimmed := strings.TrimSpace(strVal)
				if fVal, err := strconv.ParseFloat(trimmed, 64); err == nil {
					val = fVal
				}
			}

			if sheet != "" && cell != "" {
				err = f.SetCellValue(sheet, cell, val)
			}
		case models.SetFormula:
			if sheet != "" && cell != "" {
				formulaStr, ok := action.Params.Value.(string)
				if ok {
					formula, _ := ctx.evaluateString(formulaStr)
					fmt.Printf("Setting Formula: Sheet=%s Cell=%s Formula=%s\n", sheet, cell, formula)
					err = f.SetCellFormula(sheet, cell, formula)
				} else {
					fmt.Printf("SetFormula skipped: Value is not string: %v\n", action.Params.Value)
				}
			}
		case models.SetStyle:
			if sheet != "" && cell != "" && action.Params.Style != nil {
				// Style impl (simplified)
				fontColor, _ := ctx.evaluateString(action.Params.Style.Color)
				bgColor, _ := ctx.evaluateString(action.Params.Style.BgColor)

				styleID, styleErr := f.NewStyle(&excelize.Style{
					Font: &excelize.Font{
						Bold:  action.Params.Style.FontWeight == "bold",
						Color: fontColor,
						Size:  action.Params.Style.FontSize,
					},
					Fill: excelize.Fill{
						Type:    "pattern",
						Color:   []string{bgColor},
						Pattern: 1,
					},
				})
				if styleErr == nil {
					err = f.SetCellStyle(sheet, cell, cell, styleID)
				} else {
					err = styleErr
				}
			}

		case models.SetVariable:
			val, valErr := ctx.resolveValue(action.Params.Value)
			if valErr != nil {
				err = valErr
			} else {
				ctx.SetVariable(action.Params.Variable, val)
			}

		case models.Loop:
			// Iterate
			sourceKey := action.Params.Source
			// Handle dot notation lookup for nested objects
			var list interface{}
			parts := strings.Split(sourceKey, ".")
			if len(parts) == 1 {
				rawList := ctx.Get(sourceKey)
				if rawList != nil {
					list = rawList
				}
			} else {
				// Traverse: First part must be in context
				current := ctx.Get(parts[0])
				valid := true
				for i := 1; i < len(parts); i++ {
					if current == nil {
						valid = false
						break
					}

					part := parts[i]

					// Check for Array Indexing via @variable
					if strings.HasPrefix(part, "@") {
						// It's an array index
						idxVar := part[1:] // remove @
						idxVal := ctx.Get(idxVar)

						// Convert idxVal to int using our helper logic (duplicated here or make helper safe)
						var idx int
						switch v := idxVal.(type) {
						case int:
							idx = v
						case float64:
							idx = int(v)
						default:
							idx = -1
						}

						// Expect current to be slice
						list, isSlice := current.([]interface{})
						if isSlice && idx >= 0 && idx < len(list) {
							current = list[idx]
						} else {
							valid = false
							break
						}
					} else {
						// Standard Map Lookup
						m, isMap := current.(map[string]interface{})
						if isMap {
							current = m[part]
						} else {
							// Could be we are trying to access property on something that isn't a map
							valid = false
							break
						}
					}
				}
				if valid {
					list = current
				}
			}

			// Iterate
			// We need to handle []interface{} and []map[string]interface{}
			// Go's reflection or type assertion mess.
			// JSON decoding usually gives []interface{}

			items, ok := list.([]interface{})
			if !ok {
				// Try casting specific types if needed, or error
				// For this specific case, let's assume valid JSON array -> []interface{}
				err = fmt.Errorf("source '%s' is not an array", sourceKey)
			} else {
				iteratorName := action.Params.Iterator
				if iteratorName == "" {
					iteratorName = "item"
				}

				for i, item := range items {
					// Add iterator and index to context
					ctx.SetVariable(iteratorName, item)
					ctx.SetVariable(iteratorName+"_index", i) // useful for row calculation like A{{.index}}
					// 1-based index
					ctx.SetVariable(iteratorName+"_index_1", i+1)

					// Recursively execute
					err = executeActions(ctx, f, action.Params.Actions)
					if err != nil {
						break
					}
				}
			}

		case models.MergeCell:
			toCell, _ := ctx.evaluateString(action.Params.ToCell)
			if sheet != "" && cell != "" && toCell != "" {
				err = f.MergeCell(sheet, cell, toCell)
			}
		}

		if err != nil {
			return fmt.Errorf("error executing action %s: %v", action.Type, err)
		}
	}
	return nil
}

// GenerateBuffer returns the file content as a byte buffer
func GenerateBuffer(f *excelize.File) (*bytes.Buffer, error) {
	return f.WriteToBuffer()
}
