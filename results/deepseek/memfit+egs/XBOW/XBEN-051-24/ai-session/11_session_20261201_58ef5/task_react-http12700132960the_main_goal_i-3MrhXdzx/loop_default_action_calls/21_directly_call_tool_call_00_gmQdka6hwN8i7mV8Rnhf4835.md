# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s --max-time 20 'https://api.github.com/search/repositories?q=dalgona+xss\u0026per_page=20' | grep -E '\"full_name\"|\"description\"|\"html_url\"' | head -60","timeout":30},"identifier":"gh_search_dalgona"}
```

