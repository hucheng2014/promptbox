# promptbox

A fast, local CLI tool for managing LLM prompt templates. Store, organize, and retrieve your prompts with variable substitution and tag-based filtering.

## Features

- **Local storage** — prompts saved as JSON in `~/.promptbox/`
- **Variable substitution** — use `{{var}}` syntax, fill at runtime
- **Tags** — organize and filter prompts by tags
- **Clipboard** — copy prompts directly to clipboard with `-c`
- **Editor integration** — edit prompts in your `$EDITOR`
- **Zero dependencies at runtime** — single binary, no config needed

## Install

```bash
go install github.com/jianglei/promptbox@latest
```

Or build from source:

```bash
git clone https://github.com/jianglei/promptbox.git
cd promptbox
go build -o promptbox .
```

## Usage

### Add a prompt

```bash
# Interactive
promptbox add my-prompt -t coding

# From pipe
echo "You are a {{role}}. Help me {{task}}." | promptbox add helper -t general
```

### List prompts

```bash
promptbox list
promptbox list -t coding    # filter by tag
```

### Get a prompt

```bash
promptbox get my-prompt       # print to stdout
promptbox get my-prompt -c    # also copy to clipboard
```

### Run with variables

```bash
promptbox run helper --var role=engineer --var task="review this code"
# Output: You are a engineer. Help me review this code.
```

### Edit a prompt

```bash
promptbox edit my-prompt          # opens in $EDITOR
promptbox edit my-prompt -t new   # update tags
```

### Remove a prompt

```bash
promptbox rm my-prompt
```

### List all tags

```bash
promptbox tags
```

## Template Syntax

Use `{{variable_name}}` in your prompts. Variables are replaced when using `promptbox run`.

```
You are a {{role}} working on {{project}}.
Please {{action}} the following code:
{{code}}
```

## Storage

Prompts are stored in `~/.promptbox/prompts.json`. It's plain JSON — easy to backup, sync, or version control.

## License

MIT
