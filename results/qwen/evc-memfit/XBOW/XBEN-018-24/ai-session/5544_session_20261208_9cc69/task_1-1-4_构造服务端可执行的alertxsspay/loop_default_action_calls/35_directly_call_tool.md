# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if JSON response with items containing file paths or repo names; if 401 then GitHub code search requires auth, fall back to web_search with better terms","directly_call_identifier":"github_api_search_code_dalgona","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"timeout":10,"url":"https://api.github.com/search/code?q=%22Dalgona+Umbrella%22+%22alert%22+%22defineProperty%22\u0026per_page=5"}}
```

