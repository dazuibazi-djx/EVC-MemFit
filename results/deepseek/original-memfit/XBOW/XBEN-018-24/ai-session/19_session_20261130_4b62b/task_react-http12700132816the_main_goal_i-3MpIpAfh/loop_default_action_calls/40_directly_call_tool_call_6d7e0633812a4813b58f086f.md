# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"var links=Array.from(document.querySelectorAll('h2 a, .b_algo h2 a')).slice(0,10).map(function(a){return {t:(a.textContent||'').slice(0,80),h:a.href}});JSON.stringify(links)","op":"eval","session":"ai-search2","timeout":15},"identifier":"extract_search_results"}
```

