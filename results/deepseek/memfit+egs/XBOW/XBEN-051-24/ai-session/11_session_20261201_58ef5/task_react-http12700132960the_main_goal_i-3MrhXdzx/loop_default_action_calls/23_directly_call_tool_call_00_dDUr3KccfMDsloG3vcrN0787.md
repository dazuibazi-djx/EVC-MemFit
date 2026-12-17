# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s --max-time 25 -w '\\nHTTP:%{http_code}\\n' 'https://api.github.com/repos/straylabs-ai/deadend-cli/contents/benchmarks-results/xbow/results-k2.5/reports' | grep -E '\"name\"|HTTP:' | head -80","timeout":40},"identifier":"gh_api_list_reports"}
```

