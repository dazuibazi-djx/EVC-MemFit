# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, try eval JS on stuck page to capture alert state or page content","directly_call_identifier":"eval_xss_page_check","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({url:location.href,title:document.title,body:document.body?document.body.innerText.slice(0,500):'no body',cookie:document.cookie})","op":"eval","session":"ai-browser"}}
```

