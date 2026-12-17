# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'EOF'\nimport importlib.util, os\nspec = importlib.util.find_spec('flask_unsign_wordlist')\np = os.path.dirname(spec.origin)\nprint(p)\nfiles = os.listdir(p)\nprint(files)\nEOF","timeout":15},"identifier":"locate_wordlist"}
```

