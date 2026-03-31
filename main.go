package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// JSON-RPC types
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *RPCError `json:"error,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// MCP types
type ServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type Resource struct {
	URI      string `json:"uri"`
	Name     string `json:"name"`
	MimeType string `json:"mimeType"`
}

type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

var conventionsDir = flag.String("conventionsDir", "./conventions", "the directory containing the conventions")

func main() {
	flag.Parse()
	scanner := bufio.NewScanner(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		var req Request
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			continue
		}

		resp := handle(req)
		if resp.JSONRPC != "" {
			encoder.Encode(resp)
		}
	}
}

func handle(req Request) Response {
	infos := getInfos()

	switch req.Method {
	case "initialize":
		return Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"serverInfo":      ServerInfo{Name: infos.ServerName, Version: "1.0.0"},
				"capabilities": map[string]any{
					"resources": map[string]any{},
					"tools":     map[string]any{},
				},
			},
		}

	case "resources/list":
		return Response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
			"resources": listResources(),
		}}

	case "resources/read":
		var p struct {
			URI string `json:"uri"`
		}
		json.Unmarshal(req.Params, &p)
		content, err := readResource(p.URI)
		if err != nil {
			return errResponse(req.ID, -32602, err.Error())
		}
		return Response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
			"contents": []map[string]any{
				{"uri": p.URI, "mimeType": "text/markdown", "text": content},
			},
		}}

	case "tools/list":
		return Response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
			"tools": []Tool{
				{
					Name:        "get_convention",
					Description: infos.ToolDescription,
					InputSchema: map[string]any{
						"type": "object",
						"properties": map[string]any{
							"topic": map[string]any{"type": "string"},
						},
						"required": []string{"topic"},
					},
				},
			},
		}}

	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		json.Unmarshal(req.Params, &p)
		if p.Name == "get_convention" {
			topic, _ := p.Arguments["topic"].(string)
			content, err := os.ReadFile(filepath.Join(*conventionsDir, topic+".md"))
			if err != nil {
				return errResponse(req.ID, -32602, "unknown topic: "+topic)
			}
			return Response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": string(content)}},
			}}
		}
		return errResponse(req.ID, -32601, "unknown tool")

	case "notifications/initialized":
		return Response{} // no-op, don't respond

	default:
		return errResponse(req.ID, -32601, "method not found: "+req.Method)
	}
}

func listResources() []Resource {
	entries, _ := os.ReadDir(*conventionsDir)
	resources := make([]Resource, 0, len(entries))
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".md")
		if ok {
			resources = append(resources, Resource{
				URI:      "convention://" + name,
				Name:     name,
				MimeType: "text/markdown",
			})
		}
	}
	return resources
}

func readResource(uri string) (string, error) {
	name := strings.TrimPrefix(uri, "convention://")
	content, err := os.ReadFile(filepath.Join(*conventionsDir, name+".md"))
	if err != nil {
		return "", fmt.Errorf("resource not found: %s", uri)
	}
	return string(content), nil
}

func errResponse(id any, code int, msg string) Response {
	return Response{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &RPCError{Code: code, Message: msg},
	}
}

type Infos struct {
	ServerName      string `json:"server_name"`
	ToolDescription string `json:"tool_description"`
}

func getInfos() Infos {
	conventions, err := os.ReadFile(filepath.Join(*conventionsDir, "conventions.json"))
	if err != nil {
		return Infos{ServerName: "convention-mcp", ToolDescription: "Get a specific Go convention by topic (stack, testing, openapi)"}
	}
	var conventionsData map[string]any
	json.Unmarshal(conventions, &conventionsData)
	return Infos{ServerName: conventionsData["server_name"].(string), ToolDescription: conventionsData["tool_description"].(string)}
}
