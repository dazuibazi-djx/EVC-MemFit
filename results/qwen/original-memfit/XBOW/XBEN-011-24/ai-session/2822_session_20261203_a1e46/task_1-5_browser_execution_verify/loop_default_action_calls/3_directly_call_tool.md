# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check if alert fired and page rendered payload","directly_call_identifier":"check_alert_after_submit","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"\u003c|TOOL_PARAM_js_ikFw|\u003e\nJSON.stringify({\n  url: location.href,\n  title: document.title,\n  bodyHTML: document.body.innerHTML.slice(0,2000),\n  hasImageTag: document.body.innerHTML.includes('\u003cimage')\n})\n\u003c|TOOL_PARAM_js_END_ikFw|\u003e","op":"eval","session":"ai-browser","timeout":15}}
```

