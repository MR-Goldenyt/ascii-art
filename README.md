# ASCII-Art

## Description
A command-line tool written in Go that converts input text into ASCII art using customizable banner styles. The project processes text input, parses banner fonts, and prints stylized ASCII representations to the terminal.

## Authors
- Yousif Muhammad (ymuhamma)  
- Lora Mohamed (lm)

## Usage (How to Run)
1. Make sure Go is installed on your system.
2. Clone the repository:
   ```bash
   git clone https://learn.reboot01.com/git/ymuhamma/ascii-art.git
   cd ascii-art
   ```
3. Build the project:
   ```bash
   go build
   ```
4. Run the project with an input argument:
   ```bash
   ./ascii-art "Your text here"
   ```

## Implementation Details (Algorithm)
- Loads banner font files from a predefined directory.
- Validates input for printable ASCII characters.
- Splits input by newline tokens (`\n`) and processes line-by-line.
- Uses a rune-to-line slice mapping to render each character.
- Handles special cases like empty input or invalid characters.
- Preserves intentional blank lines.
- Includes a fallback for unknown characters.