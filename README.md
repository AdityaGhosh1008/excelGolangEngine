# Excel Rule Engine API Documentation

This API allows you to generate and manipulate Excel files using a JSON-based rule set.

## Base URL
`http://localhost:8080/api/v1`

## Endpoints

### 1. Process Excel (Save to Server)
- **URL**: `/process`
- **Method**: `POST`
- **Body**: JSON Rule Payload
- **Description**: Generates a file and saves it locally.

### 2. Generate Excel (Download)
- **URL**: `/generate`
- **Method**: `POST`
- **Description**: Generates a file and returns it as a download stream.

### 3. Update Local Excel
- **URL**: `/update_local`
- **Method**: `POST`
- **Description**: Applies rules to an existing local file.

### 4. Fetch Excel File
- **URL**: `/fetch/:filename`
- **Method**: `GET`
- **Description**: Downloads a file from the server.

---

## Action Reference (Deep Dive)
The `actions` array is the core of the engine. Here is every supported action with examples.

### 1. Create Sheet (`create_sheet`)
Creates a new blank worksheet.

**JSON:**
```json
{
    "type": "create_sheet",
    "params": {
        "name": "InvoiceData"
    }
}
```
**Excel Result:** A new tab appears at the bottom named "InvoiceData".

### 2. Rename Sheet (`rename_sheet`)
Renames an existing worksheet (e.g., default "Sheet1").

**JSON:**
```json
{
    "type": "rename_sheet",
    "params": {
        "sheet": "Sheet1",
        "name": "Summary"
    }
}
```
**Excel Result:** The tab "Sheet1" is now labeled "Summary".

### 3. Set Value (`set_value`)
Writes text, numbers, or boolean values into a specific cell.

**JSON:**
```json
{
    "type": "set_value",
    "params": {
        "sheet": "Summary",
        "cell": "B2",
        "value": "Total Sales"
    }
}
```
**Excel Result:** Cell **B2** contains the text "Total Sales".

### 4. Set Formula (`set_formula`)
Inserts an Excel formula.

**JSON:**
```json
{
    "type": "set_formula",
    "params": {
        "sheet": "Summary",
        "cell": "C2",
        "value": "SUM(Data!B:B)"
    }
}
```
**Excel Result:** Cell **C2** shows the calculated result (e.g., `5000`), but clicking it reveals `=SUM(Data!B:B)`.

### 5. Set Style (`set_style`)
Applies formatting to a cell.

**Supported Properties:** `font_weight` (bold), `bg_color` (hex), `font_size` (number), `color` (font hex).

**JSON:**
```json
{
    "type": "set_style",
    "params": {
        "sheet": "Summary",
        "cell": "B2",
        "style": {
            "font_weight": "bold",
            "bg_color": "FFFF00",
            "color": "FF0000"
        }
    }
}
```
**Excel Result:** Cell **B2** has a **Yellow background**, **Red text**, and is **Bold**.

### 6. Merge Cell (`merge_cell`)
Merges a range of cells into one.

**JSON:**
```json
{
    "type": "merge_cell",
    "params": {
        "sheet": "Summary",
        "cell": "A1",
        "to_cell": "D1"
    }
}
```
**Excel Result:** Cells A1 through D1 become a single large cell.

### 7. Set Variable (`set_variable`)
Defines a variable in the engine's memory for later use (doesn't modify the Excel file directly).

**JSON:**
```json
{
    "type": "set_variable",
    "params": {
        "variable": "tax_rate",
        "value": 0.2
    }
}
```
**Usage:** You can now use `{{.tax_rate}}` in subsequent actions.

### 8. Loop (`loop`)
Iterates over a list of data to generate dynamic rows.

**Using Data Context:**
Assuming your input `data` has: `"items": [{"name": "Widget", "price": 10}, {"name": "Gadget", "price": 20}]`

**JSON:**
```json
{
    "type": "loop",
    "params": {
        "source": "data.items",
        "iterator": "item",
        "actions": [
            {
                "type": "set_value",
                "params": {
                    "sheet": "Sheet1",
                    "cell": "A{{add .item_index 2}}",
                    "value": "{{.item.name}}"
                }
            },
            {
                "type": "set_value",
                "params": {
                    "sheet": "Sheet1",
                    "cell": "B{{add .item_index 2}}",
                    "value": "{{.item.price}}"
                }
            }
        ]
    }
}
```
**Excel Result:**
- Row 2: "Widget" in A2, "10" in B2
- Row 3: "Gadget" in A3, "20" in B3
*(Indices are 0-based, so `add .item_index 2` starts at row 2)*.

---

## How it Works (Example)

1. **Start the Server:**
   ```bash
   go run main.go
   ```

2. **Send a Request:**
   ```bash
   curl -X POST -H "Content-Type: application/json" -d @comprehensive_demo.json http://localhost:8080/api/v1/process
   ```

3. **Fetch the Result:**
   ```bash
   curl -O -J http://localhost:8080/api/v1/fetch/comprehensive_demo.xlsx
   ```
