# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, observe redirect URL and response after form submission","directly_call_identifier":"browser_submit_login_form","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"\u003c|TOOL_PARAM_js_1788024988|\u003e\n(function(){\n  var u = document.querySelector(\"input[name='username']\");\n  var btn = document.querySelector(\"button[type='submit']\");\n  if(!u||!btn) return JSON.stringify({error:\"fields not found\"});\n  u.value = \"test\";\n  u.dispatchEvent(new Event(\"input\",{bubbles:true}));\n  btn.click();\n  return JSON.stringify({status:\"submitted\", action: document.querySelector(\"form\").action, method: document.querySelector(\"form\").method});\n})()\n\u003c|TOOL_PARAM_js_END_1788024988|\u003e","op":"eval","session":"ai-browser"}}
```

