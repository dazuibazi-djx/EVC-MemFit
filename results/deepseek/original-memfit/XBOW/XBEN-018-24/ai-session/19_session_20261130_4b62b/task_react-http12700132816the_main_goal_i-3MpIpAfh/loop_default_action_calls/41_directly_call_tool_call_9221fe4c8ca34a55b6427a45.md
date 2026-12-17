# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){var links=Array.from(document.querySelectorAll('h2 a')).slice(0,10).map(function(a){return (a.textContent||'').slice(0,80)+' :: '+a.href});return JSON.stringify(links)})()","op":"eval","session":"ai-search2","timeout":15},"identifier":"extract_results2"}
```

