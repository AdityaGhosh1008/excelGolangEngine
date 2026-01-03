package models

// ActionType defines the type of operation to perform on the Excel file
type ActionType string

const (
	CreateSheet ActionType = "create_sheet"
	SetValue    ActionType = "set_value"
	SetFormula  ActionType = "set_formula"
	SetStyle    ActionType = "set_style"
	RenameSheet ActionType = "rename_sheet"
	SaveFile    ActionType = "save" // Internal use or explicit save
	Loop        ActionType = "loop"
	SetVariable ActionType = "set_variable"
	MergeCell   ActionType = "merge_cell"
)

// StyleParams defines the styling options
type StyleParams struct {
	FontWeight string  `json:"font_weight,omitempty"` // e.g., "bold"
	Color      string  `json:"color,omitempty"`       // e.g., "#FF0000"
	FontSize   float64 `json:"font_size,omitempty"`
	BgColor    string  `json:"bg_color,omitempty"`
}

// ActionParams holds the parameters for a specific action
type ActionParams struct {
	Sheet  string       `json:"sheet,omitempty"`
	Cell   string       `json:"cell,omitempty"`
	ToCell string       `json:"to_cell,omitempty"` // For merging: cell range end
	Value  interface{}  `json:"value,omitempty"`
	Name   string       `json:"name,omitempty"` // For sheet creation/renaming
	Style  *StyleParams `json:"style,omitempty"`

	// Loop specific parameters
	Source   string   `json:"source,omitempty"`   // Variable name of the list to iterate over
	Iterator string   `json:"iterator,omitempty"` // Name of the variable to hold the current item
	Actions  []Action `json:"actions,omitempty"`  // Actions to execute in the loop

	// SetVariable specific parameters
	Variable string `json:"variable,omitempty"` // Name of the variable to set
}

// Action represents a single step in the rule engine
type Action struct {
	Type   ActionType   `json:"type"`
	Params ActionParams `json:"params"`
}

// RulePayload represents the incoming JSON request
type RulePayload struct {
	Filename string                 `json:"filename"`
	Actions  []Action               `json:"actions"`
	Data     map[string]interface{} `json:"data,omitempty"` // Context data for templating
}
