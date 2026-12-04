# My Cool Text Editing Tool

An individual Go classwork project that provides an interactive terminal menu for basic text operations. I implemented the tool myself with help from fellow learners when debugging.

## Text operations

- Find the last character.
- Convert text to uppercase.
- Reverse characters within each word.
- Count letters and digits.
- Delete characters by index (currently needs correction).

The program accepts letters with spaces or digits without spaces and validates menu selections.

## Run the text editor

Requires Go.

```bash
git clone https://github.com/MaryJane-09/my-cool-text-editing-tool.git
cd my-cool-text-editing-tool
go run main.go
```

Enter text and choose an operation from the numbered menu.

## Additional coursework: Learn2Earn Inventory System

The separate file [learn2earn_inventory.py](learn2earn_inventory.py) is an individual Python classwork project completed with permitted AI assistance.

It supports adding and listing resources, recording loans and returns, searching, filtering and generating inventory reports.

```bash
python learn2earn_inventory.py
```

The inventory starts with sample records and keeps changes in memory during the current session. It does not persist records after exit.

## What I learned

Functions, loops, strings, input validation, slices and maps in Go, along with Python lists, dictionaries and resource-management logic.

The text editor's index-deletion operation has a known validation issue; improving it and adding automated tests are future steps. The `project/` directory contains an older quiz-game exercise.
