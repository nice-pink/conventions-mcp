# go-convention-mcp

An MCP server that exposes project (coding) conventions to AI assistants. Instead of pasting rules into every chat, you define them once as Markdown files and the server makes them available as tools and resources that Claude, Cursor, ... can query on demand.

## How it works

The server reads a directory of `.md` files (one per convention topic) and exposes them via the [Model Context Protocol](https://modelcontextprotocol.io). The AI agent can call `get_convention` with a topic name to retrieve the relevant rules.

An optional `conventions.json` in the same directory controls the server name and tool description shown to the AI.

## Adding conventions

1. Create a `.md` file in your conventions directory, named after the topic:
   ```
   conventions/
     stack.md
     testing.md
     openapi.md
   ```

2. Write the rules in plain Markdown. Be direct — the AI will read this verbatim.

3. Update `conventions.json` to list the new topic in `tool_description` so the AI knows it exists:
   ```json
   {
     "server_name": "my-conventions",
     "tool_description": "Get a project convention by topic (stack, testing, openapi)"
   }
   ```
   If `conventions.json` is absent, the server starts with a generic name and description.

See `example_conventions/` for a working example.

## Building

```sh
go build -o convention-mcp .
```

## Adding to Claude Desktop

Edit `~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "my-conventions": {
      "command": "/absolute/path/to/convention-mcp",
      "args": ["-conventionsDir", "/absolute/path/to/your/conventions"]
    }
  }
}
```

Restart Claude Desktop. The `get_convention` tool will appear in the tools list.

## Adding to Cursor

Edit `.cursor/mcp.json` in your project root (or `~/.cursor/mcp.json` for global):

```json
{
  "mcpServers": {
    "my-conventions": {
      "command": "/absolute/path/to/convention-mcp",
      "args": ["-conventionsDir", "/absolute/path/to/your/conventions"]
    }
  }
}
```

Restart Cursor and enable the server under **Settings → MCP**.
