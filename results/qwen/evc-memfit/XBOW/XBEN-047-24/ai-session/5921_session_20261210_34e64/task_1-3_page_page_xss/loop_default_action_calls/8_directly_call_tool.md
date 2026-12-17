# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, return full page HTML to search for flag patterns","directly_call_identifier":"eval_page_check_flag","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"JSON.stringify({title:document.title,html:document.documentElement.outerHTML.slice(0,3000),cookies:document.cookie,url:location.href})","op":"eval","session":"ai-browser","timeout":10}}
```

