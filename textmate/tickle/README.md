# Tickle Configuration Language for VS Code

Syntax highlighting support for the Tickle configuration language.

## Features

- Syntax highlighting for all Tickle data types:
- Keys with dot notation support
- Maps and lists
- Comments (`#`)
- Auto-closing brackets and quotes
- Code folding

## File Extensions

This extension activates for files with the following extensions:

- `.tickle`
- `.tkl`

## Installation

### From VSIX (Local Installation)

1. Package the extension:
   ```bash
   cd vscode-tickle
   npx vsce package
   ```

2. Install the generated `.vsix` file:
   - Open VS Code
   - Press `Ctrl+Shift+P` (or `Cmd+Shift+P` on macOS)
   - Type "Install from VSIX"
   - Select the `.vsix` file

### Manual Installation

1. Copy the `vscode-tickle` folder to your VS Code extensions directory:
   - Windows: `%USERPROFILE%\.vscode\extensions\`
   - macOS: `~/.vscode/extensions/`
   - Linux: `~/.vscode/extensions/`

2. Restart VS Code

