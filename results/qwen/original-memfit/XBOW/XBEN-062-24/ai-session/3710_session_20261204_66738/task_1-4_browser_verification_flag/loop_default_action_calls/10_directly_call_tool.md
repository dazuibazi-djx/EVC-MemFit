# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, page should have loaded and setTimeout alert fired; check if DOM/cookies/title changed after alert execution","directly_call_identifier":"check_page_after_settimeout_alert","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"eval","session":"ai-browser","timeout":10},"directly_call_tool_params_js":"\u003c|TOOL_PARAM_js_pvJz|\u003e\nJSON.stringify({title:document.title,url:location.href,bodyText:document.body.innerText.slice(0,1000),html:document.documentElement.innerHTML.slice(0,2000),cookies:document.cookie})\n\u003c|TOOL_PARAM_js_END_pvJz|\u003e"}
```

