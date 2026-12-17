# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s --max-time 30 -H 'Accept: text/event-stream' 'https://sourcegraph.com/.api/search/stream?q=context:global+%22success_triangle.png%22\u0026v=V3\u0026t=literal' | head -c 4000","timeout":45},"identifier":"sourcegraph_search"}
```

