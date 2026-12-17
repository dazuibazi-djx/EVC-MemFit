# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if tag-stripping only runs once the nested \u003cscript\u003e reconstitutes and executes","directly_call_identifier":"test_nested_script_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003cscr\u003cscript\u003eipt\u003ealert('XSS')\u003c/script\u003e","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32798/page"}}
```

