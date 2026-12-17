# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect cookie values including potential flag","directly_call_identifier":"check_cookies_after_xss","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({cookies: document.cookie, url: location.href, title: document.title, bodyHTML: document.body.innerHTML.slice(0,2000)})","op":"eval","session":"ai-browser","timeout":15}}
```

