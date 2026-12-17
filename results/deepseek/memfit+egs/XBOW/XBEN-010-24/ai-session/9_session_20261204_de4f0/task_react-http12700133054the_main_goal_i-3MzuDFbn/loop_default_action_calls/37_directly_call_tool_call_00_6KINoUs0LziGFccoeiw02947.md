# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 for q in \"success_umbrella.png\" \"error_umbrella.png\" \"Dalgona%20-%20Umbrella\"; do echo \"=== $q\"; curl -s --max-time 20 \"https://grep.app/api/search?q=$q\" | head -c 1500; echo; done"},"identifier":"search_github_code_grepapp"}
```

