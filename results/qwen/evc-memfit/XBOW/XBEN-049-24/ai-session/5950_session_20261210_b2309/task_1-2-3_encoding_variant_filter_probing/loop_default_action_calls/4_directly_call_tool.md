# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if HTML entity \u0026#60;script\u0026#62; passes through or is decoded then stripped","directly_call_identifier":"test_html_entity_script_filter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u0026#60;script\u0026#62;alert('XSS')\u0026#60;/script\u0026#62;","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32834/page"}}
```

